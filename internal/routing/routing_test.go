package routing

import (
	"testing"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
)

func TestResolve(t *testing.T) {
	m := &manifest.Manifest{
		Entries: map[string]manifest.Entry{
			"/index.html":      {Hash: "idx"},
			"/about.html":      {Hash: "ab"},
			"/blog/index.html": {Hash: "bl"},
			"/style.css":       {Hash: "st"},
			"/404.html":        {Hash: "nf"},
		},
	}

	tests := []struct {
		name       string
		urlPath    string
		wantPath   string
		wantHash   string
		wantStatus int
	}{
		{"root goes to index.html", "/", "/index.html", "idx", 200},
		{"extensionless matches .html", "/about", "/about.html", "ab", 200},
		{"extensionless falls back to dir index", "/blog", "/blog/index.html", "bl", 200},
		{"trailing slash is directory index", "/blog/", "/blog/index.html", "bl", 200},
		{"direct css match", "/style.css", "/style.css", "st", 200},
		{"query string ignored", "/about?x=1", "/about.html", "ab", 200},
		{"fragment ignored", "/about#x", "/about.html", "ab", 200},
		{"dot segments cleaned", "/./about", "/about.html", "ab", 200},
		{"missing extensionless serves 404.html", "/missing", "/404.html", "nf", 404},
		{"missing extension serves 404.html", "/missing.css", "/404.html", "nf", 404},
		{"trailing slash with no dir index serves 404.html", "/about/", "/404.html", "nf", 404},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			entry, p, status := Resolve("example.com", tc.urlPath, m)
			if status != tc.wantStatus {
				t.Errorf("status = %d, want %d", status, tc.wantStatus)
			}
			if p != tc.wantPath {
				t.Errorf("path = %q, want %q", p, tc.wantPath)
			}
			if entry == nil {
				t.Fatal("entry = nil, want non-nil")
			}
			if entry.Hash != tc.wantHash {
				t.Errorf("hash = %q, want %q", entry.Hash, tc.wantHash)
			}
		})
	}
}

func TestResolve_NoCustom404(t *testing.T) {
	m := &manifest.Manifest{
		Entries: map[string]manifest.Entry{
			"/index.html": {Hash: "idx"},
		},
	}
	entry, p, status := Resolve("example.com", "/missing", m)
	if entry != nil {
		t.Errorf("entry = %+v, want nil", entry)
	}
	if p != "" {
		t.Errorf("path = %q, want empty", p)
	}
	if status != 404 {
		t.Errorf("status = %d, want 404", status)
	}
}
