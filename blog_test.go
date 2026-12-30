package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePosts(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLoadPostsSortsNewestFirstAndSkipsDrafts(t *testing.T) {
	posts, err := loadPosts(writePosts(t, map[string]string{
		"2026-01-02-older.md": "# Older\n\nText.",
		"2026-03-04-newer.md": "# Newer\n\nText.",
		"undated.md":          "# Undated\n\nText.",
		"_draft.md":           "# Draft\n\nText.",
		"README.md":           "# How to add a post",
	}))
	if err != nil {
		t.Fatal(err)
	}

	var slugs []string
	for _, p := range posts {
		slugs = append(slugs, p.Slug)
	}
	if got, want := strings.Join(slugs, " "), "newer older undated"; got != want {
		t.Errorf("slugs = %q, want %q", got, want)
	}
}

func TestParsePost(t *testing.T) {
	post, err := parsePost("2026-03-04-a-post", []byte(
		"# A *good* post\n\nThe [first](/x) paragraph\nin two lines.\n\nThe second.\n\n## One\n\n### Two\n"))
	if err != nil {
		t.Fatal(err)
	}

	if post.Title != "A good post" || post.Slug != "a-post" || post.PublishedOn() != "Mar 04, 2026" {
		t.Errorf("got title %q, slug %q, date %q", post.Title, post.Slug, post.PublishedOn())
	}
	if want := "The first paragraph in two lines."; post.Summary != want {
		t.Errorf("Summary = %q, want %q", post.Summary, want)
	}
	if strings.Contains(string(post.Content), "<h1") {
		t.Error("the title is still in the body, so the page would show it twice")
	}
	if len(post.Headings) != 2 || post.Headings[0].Text != "One" || post.Headings[1].Level != 3 {
		t.Errorf("Headings = %+v", post.Headings)
	}
	for _, h := range post.Headings {
		if !strings.Contains(string(post.Content), `id="`+h.ID+`"`) {
			t.Errorf("contents links to #%s but the body has no such id", h.ID)
		}
	}
}

func TestParsePostWithoutTitleOrDate(t *testing.T) {
	post, err := parsePost("some-notes", []byte("Just text."))
	if err != nil {
		t.Fatal(err)
	}
	if post.Title != "some notes" || post.PublishedOn() != "" {
		t.Errorf("got title %q, date %q", post.Title, post.PublishedOn())
	}
}

func TestBlogHandlerOnlyServesPosts(t *testing.T) {
	parseSiteTemplates(t)
	stubSubstack(nil, nil)
	for _, path := range []string{"/blog/README", "/blog/no-such-post", "/blog/../README"} {
		rec := httptest.NewRecorder()
		blogHandler(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want %d", path, rec.Code, http.StatusNotFound)
		}
	}
}
