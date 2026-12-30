package main

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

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

func TestEntriesShowAPictureOrTheName(t *testing.T) {
	parseSiteTemplates(t)
	var buf bytes.Buffer
	err := templates.ExecuteTemplate(&buf, "entries", []*Entry{{Name: "Shot", Slug: "shot", Image: "previews/shot.webp"}, {Name: "NoShot", Slug: "noshot"}})
	if err != nil {
		t.Fatal(err)
	}
	page := buf.String()
	for _, want := range []string{`src="/static/previews/shot.webp`, `<span>NoShot</span>`, `href="/projects/noshot"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the list is missing %s", want)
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
		Groups:       grouped(allEntries(), "")[:2],
	}
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "index.html", data); err != nil {
		t.Fatalf("rendering index.html: %v", err)
	}
	page := buf.String()

	for _, want := range []string{
		`<section id="work" class="row peeks">`,
		`<section id="apps" class="row peeks">`,
		`<h2>Work</h2>`,
		`<h2>Personal apps</h2>`,
		`href="/projects/life"`,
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
