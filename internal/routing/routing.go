// Package routing resolves an HTTP request to a manifest entry. It is pure:
// no I/O, no state, no logging. The native serve process uses it; a future
// Cloudflare Workers edge router can compile the same code to WASM.
package routing

import (
	"path"
	"strings"

	"github.com/gabrielgcarvalho/launchgo-pages/internal/manifest"
)

// NotFoundPath is the manifest key used for a site's custom 404 page.
const NotFoundPath = "/404.html"

// Resolve maps an HTTP request to a manifest entry and status code:
//
//   - status 200, non-nil entry: a blob to serve
//   - status 404, non-nil entry: no match, serve /404.html as the 404 body
//   - status 404, nil entry:     no match and no /404.html in the manifest
//
// host is accepted for forward compatibility (per-host rewrites, preview
// behaviour) but is unused in Phase 2.
func Resolve(host, urlPath string, m *manifest.Manifest) (*manifest.Entry, string, int) {
	_ = host
	normalized := normalize(urlPath)

	for _, candidate := range candidates(normalized) {
		if e, ok := m.Entries[candidate]; ok {
			return &e, candidate, 200
		}
	}
	if e, ok := m.Entries[NotFoundPath]; ok {
		return &e, NotFoundPath, 404
	}
	return nil, "", 404
}

// normalize strips query/fragment, ensures a leading slash, and cleans
// "../"/"./" segments. A trailing slash is preserved so "/about/" stays
// distinguishable from "/about".
func normalize(p string) string {
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	hadTrailingSlash := len(p) > 1 && strings.HasSuffix(p, "/")
	p = path.Clean(p)
	if hadTrailingSlash && !strings.HasSuffix(p, "/") {
		p += "/"
	}
	return p
}

// candidates returns the ordered list of manifest paths to try for urlPath.
func candidates(urlPath string) []string {
	if urlPath == "/" {
		return []string{"/index.html"}
	}
	if strings.HasSuffix(urlPath, "/") {
		return []string{urlPath + "index.html"}
	}
	if path.Ext(urlPath) != "" {
		return []string{urlPath}
	}
	return []string{urlPath + ".html", urlPath + "/index.html"}
}
