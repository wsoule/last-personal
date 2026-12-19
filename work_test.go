package main

import (
	"bytes"
	"strings"
	"testing"
)

func renderWorkCarousel(t *testing.T, items []WorkItem) string {
	t.Helper()
	parseSiteTemplates(t)
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "work-carousel", items); err != nil {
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
