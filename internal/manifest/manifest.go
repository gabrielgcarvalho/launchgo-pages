// Package manifest describes the set of files that make up a deployment and
// how to find each one in the content-addressed blob store.
package manifest

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"os"
	"path/filepath"
	"time"
)

// Version is the manifest schema version that Walk emits.
const Version = 1

// Entry describes one path-to-blob mapping in a deployment.
type Entry struct {
	Hash        string `json:"hash"`
	Size        int64  `json:"size"`
	ContentType string `json:"content_type"`
}

// Manifest is the full map of site paths to blob entries.
type Manifest struct {
	Version   int              `json:"version"`
	CreatedAt time.Time        `json:"created_at"`
	Entries   map[string]Entry `json:"entries"`
}

// FileRef pairs a manifest path with its local filesystem location so the
// caller can re-open the file to upload its bytes.
type FileRef struct {
	Path        string // site path, e.g. "/index.html"
	LocalPath   string // path on disk
	Hash        string
	Size        int64
	ContentType string
}

// Walk walks dir recursively and returns a Manifest plus the list of files
// that produced it. Only regular files are included; directories, symlinks,
// and special files are skipped. FileRefs are returned in lexical order.
func Walk(dir string) (*Manifest, []FileRef, error) {
	m := &Manifest{
		Version:   Version,
		CreatedAt: time.Now().UTC(),
		Entries:   make(map[string]Entry),
	}
	var refs []FileRef

	walkErr := filepath.WalkDir(dir, func(fullPath string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, fullPath)
		if err != nil {
			return err
		}
		sitePath := "/" + filepath.ToSlash(rel)

		hash, size, err := hashFile(fullPath)
		if err != nil {
			return fmt.Errorf("hash %s: %w", sitePath, err)
		}
		ct := detectContentType(fullPath)

		m.Entries[sitePath] = Entry{Hash: hash, Size: size, ContentType: ct}
		refs = append(refs, FileRef{
			Path:        sitePath,
			LocalPath:   fullPath,
			Hash:        hash,
			Size:        size,
			ContentType: ct,
		})
		return nil
	})
	if walkErr != nil {
		return nil, nil, walkErr
	}
	return m, refs, nil
}

func hashFile(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}

func detectContentType(path string) string {
	if ct := mime.TypeByExtension(filepath.Ext(path)); ct != "" {
		return ct
	}
	return "application/octet-stream"
}
