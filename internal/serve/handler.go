// Package serve exposes the HTTP handler that resolves a request to a
// deployment, looks up the blob in object storage, and streams it with
// ETag/304 support. Manifests are cached in memory per host.
package serve

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/blobs"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
	"github.com/gabrielgcarvalho/launchgo-pages/internal/routing"
)

// Handler is the net/http.Handler for serving user sites.
type Handler struct {
	Blobs     blobs.Store
	Manifests manifest.Store
	Routes    RouteResolver
	Logger    *slog.Logger

	cache *manifestCache
}

// New constructs a Handler. The cache starts empty and lazy-loads per host.
func New(h Handler) *Handler {
	if h.Logger == nil {
		h.Logger = slog.Default()
	}
	h.cache = newManifestCache()
	return &h
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	host := r.Host
	deployID, ok := h.Routes.DeployID(host)
	if !ok {
		http.Error(w, "unknown host", http.StatusNotFound)
		return
	}

	m, err := h.cache.load(host, func() (*manifest.Manifest, error) {
		return h.Manifests.Read(r.Context(), deployID)
	})
	if err != nil {
		if errors.Is(err, manifest.ErrNotFound) {
			http.Error(w, "deployment not found", http.StatusNotFound)
			return
		}
		h.Logger.Error("load manifest", "host", host, "deploy_id", deployID, "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	entry, _, status := routing.Resolve(host, r.URL.Path, m)
	if entry == nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	etag := `"` + entry.Hash + `"`
	if r.Header.Get("If-None-Match") == etag {
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, no-cache")
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, no-cache")
	w.Header().Set("Content-Type", entry.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(entry.Size, 10))
	w.WriteHeader(status)

	if r.Method == http.MethodHead {
		return
	}

	body, err := h.Blobs.Get(r.Context(), entry.Hash)
	if err != nil {
		// Headers already flushed; log and end the response.
		h.Logger.Error("get blob", "hash", entry.Hash, "err", err)
		return
	}
	defer body.Close()
	if _, err := io.Copy(w, body); err != nil {
		h.Logger.Warn("copy blob", "hash", entry.Hash, "err", err)
	}
}

// manifestCache is a trivial host→manifest cache. It never evicts; Phase 4
// adds invalidation on promote.
type manifestCache struct {
	mu     sync.RWMutex
	byHost map[string]*manifest.Manifest
}

func newManifestCache() *manifestCache {
	return &manifestCache{byHost: make(map[string]*manifest.Manifest)}
}

func (c *manifestCache) load(host string, loader func() (*manifest.Manifest, error)) (*manifest.Manifest, error) {
	c.mu.RLock()
	m, ok := c.byHost[host]
	c.mu.RUnlock()
	if ok {
		return m, nil
	}
	m, err := loader()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.byHost[host] = m
	c.mu.Unlock()
	return m, nil
}
