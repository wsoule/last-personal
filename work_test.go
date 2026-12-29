package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

func renderWorkList(t *testing.T, name string, items []WorkItem) string {
	t.Helper()
	parseSiteTemplates(t)
	var buf bytes.Buffer
	list := WorkList{ID: "test", Title: "Test", Items: items}
	if err := templates.ExecuteTemplate(&buf, name, list); err != nil {
		t.Fatalf("rendering %s: %v", name, err)
	}
	return buf.String()
}

func TestWorkItemsCoverRequestedProjects(t *testing.T) {
	want := []string{"dispatch", "loggit", "concessioneasy", "rankodex", "minsofzen", "pocketbound"}
	got := workItems()
	if len(got) != len(want) {
		t.Fatalf("workItems() has %d projects, want %d", len(got), len(want))
	}
	for i, slug := range want {
		if got[i].Slug != slug {
			t.Errorf("project %d slug = %q, want %q", i, got[i].Slug, slug)
		}
	}
}

func TestWorkListsRenderImageOrNameAndLink(t *testing.T) {
	for _, name := range []string{"work-rows", "work-strip"} {
		page := renderWorkList(t, name, []WorkItem{
			{Name: "Shot", Slug: "shot", URL: "https://a.example/", Image: "previews/shot.webp"},
			{Name: "NoShot", Slug: "noshot"},
		})
		if !strings.Contains(page, `src="/static/previews/shot.webp`) {
			t.Errorf("%s: project with an image does not render it", name)
		}
		if !strings.Contains(page, `<span class="preview-name" aria-hidden="true">NoShot</span>`) {
			t.Errorf("%s: project without an image does not show its name instead", name)
		}
		if !strings.Contains(page, `rel="noopener">a.example</a>`) {
			t.Errorf("%s: project with a page does not link to it by domain", name)
		}
		if strings.Contains(page, `href=""`) {
			t.Errorf("%s: project without a URL renders an empty link", name)
		}
	}
}

func TestWorkImageOnlySetWhenFileExists(t *testing.T) {
	for _, w := range workItems() {
		if w.Image != "" && w.Image != "previews/"+w.Slug+".webp" {
			t.Errorf("%s: Image = %q, want previews/%s.webp", w.Name, w.Image, w.Slug)
		}
	}
}

func TestPersonalApps(t *testing.T) {
	want := []string{"life", "write", "morning-brief", "offscript", "slides", "excalidraw", "devsweep", "jev-downloads"}
	got := personalApps()
	if len(got) != len(want) {
		t.Fatalf("personalApps() has %d projects, want %d", len(got), len(want))
	}
	for i, slug := range want {
		if got[i].Slug != slug {
			t.Errorf("project %d slug = %q, want %q", i, got[i].Slug, slug)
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

func TestHomeRendersBothWorkListsWithUniqueIDs(t *testing.T) {
	parseSiteTemplates(t)
	data := PageData{
		BasePageData: BasePageData{CurrentPage: "home"},
		Name:         "Wyat",
		Work:         WorkList{ID: "work", Title: "Work", Items: workItems()},
		Apps:         WorkList{ID: "apps", Title: "Personal apps", Items: personalApps()},
	}
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "index.html", data); err != nil {
		t.Fatalf("rendering index.html: %v", err)
	}
	page := buf.String()

	for _, want := range []string{
		`<section id="work">`,
		`<section id="apps" data-strip>`,
		`<h2>Work</h2>`,
		`<h2>Personal apps</h2>`,
		`id="apps-life"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("home page is missing %s", want)
		}
	}
	seen := map[string]bool{}
	for _, m := range regexp.MustCompile(`\sid="([^"]+)"`).FindAllStringSubmatch(page, -1) {
		if seen[m[1]] {
			t.Errorf("duplicate id %q on the home page", m[1])
		}
		seen[m[1]] = true
	}
}
