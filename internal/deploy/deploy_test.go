package deploy

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/blobs"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
)

func TestRun(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.html"), "<h1>hi</h1>")
	mustWrite(t, filepath.Join(dir, "a", "b.css"), "body{}")

	bs := blobs.NewMemStore()
	mw := manifest.NewMemWriter()

	id, err := Run(context.Background(), Config{Dir: dir, Blobs: bs, Manifests: mw})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if id == "" {
		t.Fatal("empty deploy id")
	}
	m := mw.Get(id)
	if m == nil {
		t.Fatal("manifest not written")
	}
	if len(m.Entries) != 2 {
		t.Errorf("entries = %d, want 2", len(m.Entries))
	}
	for p, e := range m.Entries {
		has, _ := bs.Has(context.Background(), e.Hash)
		if !has {
			t.Errorf("blob for %s not uploaded", p)
		}
	}
}

func TestRun_SkipsExistingBlobs(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "a.txt"), "shared")
	mustWrite(t, filepath.Join(dir, "b.txt"), "shared") // same bytes → same hash

	bs := blobs.NewMemStore()
	mw := manifest.NewMemWriter()

	if _, err := Run(context.Background(), Config{Dir: dir, Blobs: bs, Manifests: mw}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	// Second deployment of identical content should re-use the blob.
	id2, err := Run(context.Background(), Config{Dir: dir, Blobs: bs, Manifests: mw})
	if err != nil {
		t.Fatalf("Run (2): %v", err)
	}
	m := mw.Get(id2)
	if len(m.Entries) != 2 {
		t.Errorf("entries = %d, want 2", len(m.Entries))
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
