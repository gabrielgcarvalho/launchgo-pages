package serve

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/blobs"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
)

func newTestHandler(t *testing.T) (*Handler, *blobs.MemStore, *manifest.MemStore) {
	t.Helper()
	ctx := context.Background()

	bs := blobs.NewMemStore()
	for hash, body := range map[string]string{
		"idx": "<h1>home</h1>",
		"ab":  "<h1>about</h1>",
		"nf":  "<h1>not found</h1>",
	} {
		if err := bs.Put(ctx, hash, strings.NewReader(body), int64(len(body)), "text/html; charset=utf-8"); err != nil {
			t.Fatalf("seed blob %s: %v", hash, err)
		}
	}

	ms := manifest.NewMemStore()
	m := &manifest.Manifest{
		Version: manifest.Version,
		Entries: map[string]manifest.Entry{
			"/index.html": {Hash: "idx", Size: 13, ContentType: "text/html; charset=utf-8"},
			"/about.html": {Hash: "ab", Size: 14, ContentType: "text/html; charset=utf-8"},
			"/404.html":   {Hash: "nf", Size: 19, ContentType: "text/html; charset=utf-8"},
		},
	}
	if err := ms.Write(ctx, "dep-1", m); err != nil {
		t.Fatalf("seed manifest: %v", err)
	}

	h := New(Handler{
		Blobs:     bs,
		Manifests: ms,
		Routes:    StaticRoutes{"site.local": "dep-1"},
	})
	return h, bs, ms
}

func request(method, host, urlPath string, headers map[string]string) *http.Request {
	r := httptest.NewRequest(method, "http://"+host+urlPath, nil)
	r.Host = host
	for k, v := range headers {
		r.Header.Set(k, v)
	}
	return r
}

func TestHandler_ServeIndex(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("GET", "site.local", "/", nil))

	if rr.Code != 200 {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Errorf("content-type = %q", ct)
	}
	if etag := rr.Header().Get("ETag"); etag != `"idx"` {
		t.Errorf("etag = %q", etag)
	}
	if got := rr.Body.String(); got != "<h1>home</h1>" {
		t.Errorf("body = %q", got)
	}
}

func TestHandler_ExtensionlessFallback(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("GET", "site.local", "/about", nil))

	if rr.Code != 200 {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	if got := rr.Body.String(); got != "<h1>about</h1>" {
		t.Errorf("body = %q", got)
	}
}

func TestHandler_Custom404(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("GET", "site.local", "/does-not-exist", nil))

	if rr.Code != 404 {
		t.Errorf("status = %d, want 404", rr.Code)
	}
	if got := rr.Body.String(); got != "<h1>not found</h1>" {
		t.Errorf("body = %q", got)
	}
}

func TestHandler_IfNoneMatch304(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("GET", "site.local", "/", map[string]string{
		"If-None-Match": `"idx"`,
	}))

	if rr.Code != 304 {
		t.Errorf("status = %d, want 304", rr.Code)
	}
	if n, _ := io.Copy(io.Discard, rr.Body); n != 0 {
		t.Errorf("304 body bytes = %d, want 0", n)
	}
	if etag := rr.Header().Get("ETag"); etag != `"idx"` {
		t.Errorf("etag = %q", etag)
	}
}

func TestHandler_Head(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("HEAD", "site.local", "/", nil))

	if rr.Code != 200 {
		t.Errorf("status = %d, want 200", rr.Code)
	}
	if n, _ := io.Copy(io.Discard, rr.Body); n != 0 {
		t.Errorf("HEAD body bytes = %d, want 0", n)
	}
	if cl := rr.Header().Get("Content-Length"); cl != "13" {
		t.Errorf("content-length = %q, want 13", cl)
	}
}

func TestHandler_MethodNotAllowed(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("POST", "site.local", "/", nil))

	if rr.Code != 405 {
		t.Errorf("status = %d, want 405", rr.Code)
	}
	if a := rr.Header().Get("Allow"); a != "GET, HEAD" {
		t.Errorf("allow = %q", a)
	}
}

func TestHandler_UnknownHost(t *testing.T) {
	h, _, _ := newTestHandler(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, request("GET", "other.local", "/", nil))

	if rr.Code != 404 {
		t.Errorf("status = %d, want 404", rr.Code)
	}
}

type countingStore struct {
	inner manifest.Store
	reads int
}

func (c *countingStore) Write(ctx context.Context, id string, m *manifest.Manifest) error {
	return c.inner.Write(ctx, id, m)
}
func (c *countingStore) Read(ctx context.Context, id string) (*manifest.Manifest, error) {
	c.reads++
	return c.inner.Read(ctx, id)
}

func TestHandler_ManifestCached(t *testing.T) {
	h, _, ms := newTestHandler(t)
	cs := &countingStore{inner: ms}
	h.Manifests = cs

	for i := 0; i < 3; i++ {
		rr := httptest.NewRecorder()
		h.ServeHTTP(rr, request("GET", "site.local", "/", nil))
		if rr.Code != 200 {
			t.Fatalf("request %d: %d", i, rr.Code)
		}
	}
	if cs.reads != 1 {
		t.Errorf("manifest reads = %d, want 1", cs.reads)
	}
}
