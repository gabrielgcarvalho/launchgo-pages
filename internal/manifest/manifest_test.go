package manifest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWalk(t *testing.T) {
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "index.html"), "<h1>hi</h1>")
	mustWrite(t, filepath.Join(dir, "a", "b.css"), "body{}")

	m, refs, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	if m.Version != Version {
		t.Errorf("version = %d, want %d", m.Version, Version)
	}
	if len(m.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(m.Entries))
	}
	if _, ok := m.Entries["/index.html"]; !ok {
		t.Error("missing /index.html")
	}
	if _, ok := m.Entries["/a/b.css"]; !ok {
		t.Error("missing /a/b.css")
	}
	if len(refs) != 2 {
		t.Errorf("refs = %d, want 2", len(refs))
	}
	for _, ref := range refs {
		if ref.Hash == "" || ref.Size == 0 {
			t.Errorf("bad ref: %+v", ref)
		}
	}
	if ct := m.Entries["/index.html"].ContentType; !strings.HasPrefix(ct, "text/html") {
		t.Errorf("/index.html content type = %q, want prefix text/html", ct)
	}
}

func TestWalk_KnownHash(t *testing.T) {
	dir := t.TempDir()
	// sha256("hello") = 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
	mustWrite(t, filepath.Join(dir, "greet.txt"), "hello")

	m, _, err := Walk(dir)
	if err != nil {
		t.Fatalf("Walk: %v", err)
	}
	e := m.Entries["/greet.txt"]
	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	if e.Hash != want {
		t.Errorf("hash = %q, want %q", e.Hash, want)
	}
	if e.Size != 5 {
		t.Errorf("size = %d, want 5", e.Size)
	}
}

func TestManifestJSONRoundtrip(t *testing.T) {
	orig := &Manifest{
		Version:   Version,
		CreatedAt: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC),
		Entries: map[string]Entry{
			"/x.txt": {Hash: "abc", Size: 3, ContentType: "text/plain; charset=utf-8"},
		},
	}
	b, err := json.Marshal(orig)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var got Manifest
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got.Version != orig.Version {
		t.Errorf("version mismatch")
	}
	if !got.CreatedAt.Equal(orig.CreatedAt) {
		t.Errorf("created_at: got %v, want %v", got.CreatedAt, orig.CreatedAt)
	}
	if got.Entries["/x.txt"] != orig.Entries["/x.txt"] {
		t.Errorf("entries mismatch: got %+v", got.Entries["/x.txt"])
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
