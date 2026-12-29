package main

import (
	"compress/gzip"
	"net/http"
	"strings"
)

// staticFiles serves static/. A file asked for by its content hash (assetURL)
// or a font never changes, so browsers can keep it instead of asking again on
// every visit. To change a font, give the new file a new name.
func staticFiles() http.Handler {
	files := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		keep := "public, max-age=3600"
		if r.URL.Query().Has("v") || strings.HasPrefix(r.URL.Path, "/static/fonts/") {
			keep = "public, max-age=31536000, immutable"
		}
		files.ServeHTTP(keeper{w, keep}, r)
	})
}

// keeper sets how long to keep a file, but only when there is one: a missing
// file is not worth remembering.
type keeper struct {
	http.ResponseWriter
	keep string
}

func (k keeper) WriteHeader(status int) {
	if status < http.StatusBadRequest {
		k.Header().Set("Cache-Control", k.keep)
	}
	k.ResponseWriter.WriteHeader(status)
}

// compressed gzips text on its way out. Pictures and fonts are packed already.
func compressed(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") || r.Header.Get("Range") != "" ||
			r.Header.Get("Upgrade") != "" || r.Method == http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		g := &gzipWriter{ResponseWriter: w}
		defer g.close()
		next.ServeHTTP(g, r)
	})
}

type gzipWriter struct {
	http.ResponseWriter
	zip     *gzip.Writer // nil when this answer goes out as it is
	started bool
}

func (g *gzipWriter) WriteHeader(status int) {
	if g.started {
		return
	}
	g.started = true
	h := g.Header()
	kind, _, _ := strings.Cut(h.Get("Content-Type"), ";")
	switch kind {
	case "text/html", "text/css", "text/plain", "text/javascript", "text/xml", "application/xml":
		h.Add("Vary", "Accept-Encoding")
		if status != http.StatusNoContent && status != http.StatusNotModified && h.Get("Content-Encoding") == "" {
			h.Set("Content-Encoding", "gzip")
			h.Del("Content-Length")
			g.zip = gzip.NewWriter(g.ResponseWriter)
		}
	}
	g.ResponseWriter.WriteHeader(status)
}

func (g *gzipWriter) Write(b []byte) (int, error) {
	if !g.started {
		if g.Header().Get("Content-Type") == "" {
			g.Header().Set("Content-Type", http.DetectContentType(b))
		}
		g.WriteHeader(http.StatusOK)
	}
	if g.zip != nil {
		return g.zip.Write(b)
	}
	return g.ResponseWriter.Write(b)
}

func (g *gzipWriter) close() {
	if g.zip != nil {
		g.zip.Close()
	}
}
