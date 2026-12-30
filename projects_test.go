package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

var (
	anchorPattern = regexp.MustCompile(`href="#([^"]+)"`)
	idPattern     = regexp.MustCompile(`id="([^"]+)"`)
)

func renderProjectsPage(t *testing.T, tag string) string {
	t.Helper()
	parseSiteTemplates(t)
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "projects.html", projectsPage(tag)); err != nil {
		t.Fatalf("rendering projects.html: %v", err)
	}
	return buf.String()
}

func getProject(t *testing.T, slug string) *httptest.ResponseRecorder {
	t.Helper()
	parseSiteTemplates(t)
	rec := httptest.NewRecorder()
	projectHandler(rec, httptest.NewRequest(http.MethodGet, "/projects/"+slug, nil))
	return rec
}

func TestEveryProjectHasALineAndAPageThatLeadsOn(t *testing.T) {
	all := allEntries()
	page := renderProjectsPage(t, "")
	seen := map[string]bool{}
	for i, e := range all {
		if e.Line == "" || seen[e.Slug] {
			t.Errorf("%s: line %q, listed before: %v", e.Slug, e.Line, seen[e.Slug])
		}
		seen[e.Slug] = true
		if !strings.Contains(page, `href="/projects/`+e.Slug+`"`) {
			t.Errorf("the projects page doesn't link to %s", e.Slug)
		}
		own := getProject(t, e.Slug)
		if own.Code != http.StatusOK || i+1 < len(all) && !strings.Contains(own.Body.String(), `href="/projects/`+all[i+1].Slug+`"`) {
			t.Errorf("%s = %d, or it doesn't lead to the next project", e.Slug, own.Code)
		}
	}
}

func TestTagsOnlyShowWhatExists(t *testing.T) {
	for _, e := range allEntries() {
		for _, tag := range e.Tech {
			if len(projectsPage(tagSlug(tag)).Groups) == 0 {
				t.Errorf("%s's tag %q leads nowhere", e.Slug, tag)
			}
		}
	}
	page := renderProjectsPage(t, "rust")
	if !strings.Contains(page, "<h1>Rust</h1>") || !strings.Contains(page, "/projects/dispatch") || strings.Contains(page, "/projects/loggit") {
		t.Error("the Rust page should list Dispatch and not Loggit")
	}
	for _, path := range []string{"/projects/nope", "/projects/../main.go"} {
		if rec := getProject(t, strings.TrimPrefix(path, "/projects/")); rec.Code != http.StatusNotFound {
			t.Errorf("%s = %d, want 404", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	projectsHandler(rec, httptest.NewRequest(http.MethodGet, "/projects?tag=cobol", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("an unknown tag = %d, want 404", rec.Code)
	}
}

func TestProjectsPageHasNoDeadAnchors(t *testing.T) {
	// Render with the real project list so the page-toc is checked against
	// the sections it actually links to.
	page := renderProjectsPage(t, "")

	ids := map[string]bool{}
	for _, m := range idPattern.FindAllStringSubmatch(page, -1) {
		ids[m[1]] = true
	}

	for _, m := range anchorPattern.FindAllStringSubmatch(page, -1) {
		if target := m[1]; !ids[target] {
			t.Errorf("page-toc links to #%s but no element has that id", target)
		}
	}
}

func TestShowcaseProjectsIncludeLoggitAndDispatch(t *testing.T) {
	byName := map[string]Project{}
	for _, p := range showcaseProjects() {
		byName[p.Name] = p
	}

	loggit, ok := byName["Loggit"]
	if !ok {
		t.Fatal("showcaseProjects() missing Loggit")
	}
	if loggit.LiveURL != "https://useloggit.app" {
		t.Errorf("Loggit.LiveURL = %q, want https://useloggit.app", loggit.LiveURL)
	}
	// useloggit.app sends frame-ancestors 'self', so a preview would render blank.
	if loggit.IframeURL != "" {
		t.Errorf("Loggit.IframeURL = %q, want empty (the site refuses framing)", loggit.IframeURL)
	}

	dispatch, ok := byName["Dispatch"]
	if !ok {
		t.Fatal("showcaseProjects() missing Dispatch")
	}
	if dispatch.LiveURL != "https://dispatch.foo" {
		t.Errorf("Dispatch.LiveURL = %q, want https://dispatch.foo", dispatch.LiveURL)
	}
}

func TestEveryShowcaseProjectHasASlug(t *testing.T) {
	for _, p := range showcaseProjects() {
		if p.Slug == "" {
			t.Errorf("project %q has no Slug", p.Name)
		}
	}
}

func TestLoggitLinksToTheAppStore(t *testing.T) {
	var loggit Project
	for _, p := range showcaseProjects() {
		if p.Name == "Loggit" {
			loggit = p
		}
	}

	const want = "https://apps.apple.com/us/app/loggit-movies-books-games/id6766703437"
	if loggit.AppStoreURL != want {
		t.Errorf("Loggit.AppStoreURL = %q, want %q", loggit.AppStoreURL, want)
	}
}

func TestProjectPageLinksToTheAppStoreOnlyWhenThereIsOne(t *testing.T) {
	if page := getProject(t, "loggit").Body.String(); !strings.Contains(page, `href="https://apps.apple.com/us/app/loggit-movies-books-games/id6766703437"`) {
		t.Error("Loggit's page is missing the App Store link")
	}
	if page := getProject(t, "life").Body.String(); strings.Contains(page, "App Store") {
		t.Error("Life's page shows an App Store link")
	}
}

func TestProjectsPageListsOnlyTheHandPickedRepos(t *testing.T) {
	parseSiteTemplates(t)
	var buf bytes.Buffer
	if err := templates.ExecuteTemplate(&buf, "projects.html", ProjectsPageData{Repos: goodRepos()}); err != nil {
		t.Fatalf("rendering projects.html: %v", err)
	}
	for _, r := range goodRepos() {
		if r.Description == "" || r.Language == "" {
			t.Errorf("%s needs a description and a language", r.Name)
		}
		if !strings.Contains(buf.String(), `href="https://github.com/wsoule/`+r.Name+`"`) {
			t.Errorf("page does not link to %s", r.Name)
		}
	}
}
