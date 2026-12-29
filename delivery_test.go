package main

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func get(h http.Handler, path string, headers ...string) *http.Response {
	r := httptest.NewRequest("GET", path, nil)
	for i := 0; i < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Result()
}

func TestBrowsersKeepFilesThatNeverChange(t *testing.T) {
	for path, want := range map[string]string{
		assetURL("style.css"):               "immutable",
		"/static/fonts/literata.woff2":      "immutable",
		"/static/robots.txt":                "max-age=3600",
		"/static/art/no-such-file.webp?v=1": "",
	} {
		got := get(staticFiles(), path).Header.Get("Cache-Control")
		if want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: Cache-Control = %q, want %q", path, got, want)
		}
	}
}

func TestTextIsCompressedAndPicturesAreNot(t *testing.T) {
	site := compressed(staticFiles())
	raw, err := os.ReadFile("static/style.css")
	if err != nil {
		t.Fatal(err)
	}

	packed := get(site, assetURL("style.css"), "Accept-Encoding", "br, gzip")
	if packed.Header.Get("Content-Encoding") != "gzip" || packed.Header.Get("Content-Length") != "" {
		t.Fatalf("headers = %v, want gzip and no stale length", packed.Header)
	}
	unzip, err := gzip.NewReader(packed.Body)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(unzip); err != nil || string(got) != string(raw) {
		t.Errorf("the stylesheet didn't survive the trip: %v", err)
	}

	for name, res := range map[string]*http.Response{
		"a picture":           get(site, assetURL("art/trout-1200.webp"), "Accept-Encoding", "gzip"),
		"a browser without":   get(site, assetURL("style.css")),
		"a part of a file":    get(site, assetURL("style.css"), "Accept-Encoding", "gzip", "Range", "bytes=0-9"),
		"an unchanged answer": get(site, assetURL("style.css"), "Accept-Encoding", "gzip", "If-Modified-Since", packed.Header.Get("Last-Modified")),
	} {
		if got := res.Header.Get("Content-Encoding"); got != "" {
			t.Errorf("%s: Content-Encoding = %q, want none", name, got)
		}
	}
}
