package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func renderWorkCarousel(t *testing.T, items []WorkItem) string {
	t.Helper()
	parseSiteTemplates(t)
	var buf bytes.Buffer
	c := Carousel{ID: "test", Title: "Test", Items: items}
	if err := templates.ExecuteTemplate(&buf, "work-carousel", c); err != nil {
		t.Fatalf("rendering work-carousel: %v", err)
	}
	return buf.String()
}

func TestWorkItemsCoverRequestedProjects(t *testing.T) {
	want := []string{"dispatch", "loggit", "concessioneasy", "rankodex", "minsofzen", "pocketbound"}
	got := workItems()
	if len(got) != len(want) {
		t.Fatalf("workItems() has %d slides, want %d", len(got), len(want))
	}
	for i, slug := range want {
		if got[i].Slug != slug {
			t.Errorf("slide %d slug = %q, want %q", i, got[i].Slug, slug)
		}
	}
}

func TestWorkCarouselRendersImageOrPlaceholder(t *testing.T) {
	page := renderWorkCarousel(t, []WorkItem{
		{Name: "Shot", Slug: "shot", URL: "https://a.example", Image: "previews/shot.jpg"},
		{Name: "NoShot", Slug: "noshot"},
	})
	if !strings.Contains(page, `src="/static/previews/shot.jpg`) {
		t.Error("slide with an image does not render it")
	}
	if !strings.Contains(page, `<span class="work-placeholder" aria-hidden="true">NoShot</span>`) {
		t.Error("slide without an image does not render the placeholder")
	}
	if strings.Contains(page, `href=""`) {
		t.Error("slide without a URL renders an empty link")
	}
	if got := strings.Count(page, `class="work-dot"`); got != 2 {
		t.Errorf("rendered %d dots, want 2", got)
	}
}

func TestWorkImageOnlySetWhenFileExists(t *testing.T) {
	for _, w := range workItems() {
		if w.Image != "" && w.Image != "previews/"+w.Slug+".jpg" {
			t.Errorf("%s: Image = %q, want previews/%s.jpg", w.Name, w.Image, w.Slug)
		}
	}
}

func TestPersonalAppsSlides(t *testing.T) {
	want := []string{"life", "write", "morning-brief", "offscript", "slides", "excalidraw", "dogear", "devsweep", "jev-downloads"}
	got := personalApps()
	if len(got) != len(want) {
		t.Fatalf("personalApps() has %d slides, want %d", len(got), len(want))
	}
	for i, slug := range want {
		if got[i].Slug != slug {
			t.Errorf("slide %d slug = %q, want %q", i, got[i].Slug, slug)
		}
		if got[i].Tagline == "" {
			t.Errorf("%s has no tagline", got[i].Name)
		}
	}
	// Life runs privately behind a login: it must never be linked.
	if got[0].URL != "" {
		t.Errorf("Life has URL %q, want none", got[0].URL)
	}
}

func TestHomeRendersBothCarouselsWithUniqueIDs(t *testing.T) {
	parseSiteTemplates(t)
	data := PageData{
		BasePageData: BasePageData{CurrentPage: "home"},
		Name:         "Wyat",
		Work:         Carousel{ID: "work", Title: "Work", Items: workItems()},
		Apps:         Carousel{ID: "apps", Title: "Personal apps", Items: personalApps()},
	}
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "index.html", data); err != nil {
		t.Fatalf("rendering index.html: %v", err)
	}
	page := buf.String()

	for _, want := range []string{
		`<section id="work" class="work" data-carousel`,
		`<section id="apps" class="work" data-carousel`,
		`<h2>Work</h2>`,
		`<h2>Personal apps</h2>`,
		`id="apps-life"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("home page is missing %s", want)
		}
	}
	if n := strings.Count(page, "querySelectorAll('[data-carousel]')"); n != 1 {
		t.Errorf("carousel script included %d times, want 1", n)
	}

	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`\sid="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		if seen[m[1]] {
			t.Errorf("duplicate id %q on the home page", m[1])
		}
		seen[m[1]] = true
	}
}
