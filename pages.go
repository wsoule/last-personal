package main

import (
	"html/template"
	"net/http"
	"slices"
	"strings"
)

// Entry is one project: a line in the lists, and a page of its own at
// /projects/<slug>. Every page leads on to the next one.
type Entry struct {
	Name     string
	Slug     string
	Line     string // the few words beside the name
	Group    string
	Text     []template.HTML
	Tech     []string
	Live     string
	AppStore string
	Source   string
	Image    string
	Prev     *Entry
	Next     *Entry
}

// Site is the project's address without the scheme.
func (e Entry) Site() string { return WorkItem{URL: e.Live}.Domain() }

// EntryGroup is one titled list on the projects page.
type EntryGroup struct {
	Title   string
	Entries []*Entry
}

const (
	groupWork = "Work"
	groupApps = "Personal apps"
)

// lines holds the words beside each name.
var lines = map[string]string{
	"dispatch":       "Mission control for teams running coding agents",
	"loggit":         "Everything you watch, read and play",
	"concessioneasy": "A register for school concession stands",
	"rankodex":       "Countries, states and cities, head to head",
	"minsofzen":      "A Zentangle studio, moved to Shopify",
	"pocketbound":    "Whole books, pocket size, bound by hand",
	"life":           "My second brain",
	"write":          "A dead-simple Markdown app for macOS",
	"morning-brief":  "Newsletters, printed as one newspaper",
	"offscript":      "A teleprompter that follows your voice",
	"slides":         "Slide decks drawn with Apple Pencil",
	"excalidraw":     "Slides that replay as they were drawn",
	"devsweep":       "Cleans up after my coding agents",
	"jev-downloads":  "Asks an AI where each download should go",
	"query":          "A desktop SQL client",
}

// writeUps replace the text on a project's page where there's more to say.
var writeUps = map[string][]template.HTML{
	"dispatch": {
		`Everyone shares the same tasks, and each agent gets its own copy of the code.`,
		`We are currently in the age of "We can build anything", so I built a tool to make building easier.`,
	},
	"loggit": {
		`I built Loggit because all apps right now have no good way to show the quality of the media, and your personal rating. Also, no platform can help you visualize your taste across media. Loggit does both.`,
		`<a href="/#matrix">Here's my matrix</a>.`,
	},
	"rankodex": {
		`Population data sites are full of numbers but bad at comparing them. Rankodex is built around the comparison.`,
		`Try <a href="https://rankodex.com/vs/state/california-vs-texas" target="_blank" rel="noopener">California vs Texas</a> or <a href="https://rankodex.com/vs/country/china-vs-united-states" target="_blank" rel="noopener">China vs the USA</a>.`,
	},
}

// allEntries returns every project in reading order, each linked to the one
// before and after it.
func allEntries() []*Entry {
	var all []*Entry
	bySlug := map[string]*Entry{}
	add := func(group string, items []WorkItem) {
		for _, w := range items {
			e := &Entry{Name: w.Name, Slug: w.Slug, Group: group, Live: w.URL, Image: w.Image, Text: words(w.Tagline)}
			if strings.HasPrefix(w.URL, "https://github.com/") {
				e.Live, e.Source = "", w.URL
			}
			all, bySlug[w.Slug] = append(all, e), e
		}
	}
	add(groupWork, workItems())
	add(groupApps, personalApps())
	for _, p := range showcaseProjects() {
		e := bySlug[p.Slug]
		if e == nil {
			e = &Entry{Name: p.Name, Slug: p.Slug, Group: groupApps, Live: p.LiveURL, Text: words(p.Description)}
			all = append(all, e)
		}
		e.Tech, e.AppStore, e.Source = p.Tech, p.AppStoreURL, p.GitHubURL
	}
	for i, e := range all {
		if line, ok := lines[e.Slug]; ok {
			e.Line = line
		}
		if more, ok := writeUps[e.Slug]; ok {
			e.Text = more
		}
		if i > 0 {
			e.Prev, all[i-1].Next = all[i-1], e
		}
	}
	return all
}

// words is plain text as a page's one paragraph, or none.
func words(text string) []template.HTML {
	if text == "" {
		return nil
	}
	return []template.HTML{template.HTML(template.HTMLEscapeString(text))}
}

// grouped splits entries under their titles, keeping only those made with tag
// when one is given.
func grouped(all []*Entry, tag string) []EntryGroup {
	var groups []EntryGroup
	for _, title := range []string{groupWork, groupApps} {
		g := EntryGroup{Title: title}
		for _, e := range all {
			if e.Group == title && (tag == "" || slices.ContainsFunc(e.Tech, func(t string) bool { return tagSlug(t) == tag })) {
				g.Entries = append(g.Entries, e)
			}
		}
		if len(g.Entries) > 0 {
			groups = append(groups, g)
		}
	}
	return groups
}

// tagSlug is a tag as it reads in an address: "React Native" is react-native.
func tagSlug(tag string) string {
	return strings.ReplaceAll(strings.ToLower(tag), " ", "-")
}

// projectsPage gathers the projects page, whole or for one tag.
func projectsPage(tag string) ProjectsPageData {
	data := ProjectsPageData{BasePageData: BasePageData{CurrentPage: "projects"}, Groups: grouped(allEntries(), tag)}
	for _, e := range showcaseProjects() {
		for _, t := range e.Tech {
			if tag != "" && tagSlug(t) == tag {
				data.Tag = t
			}
		}
	}
	for _, r := range goodRepos() {
		if tag == "" || tagSlug(r.Language) == tag {
			data.Repos = append(data.Repos, r)
			if tag != "" {
				data.Tag = r.Language
			}
		}
	}
	return data
}

// ProjectPageData represents data passed to one project's page
type ProjectPageData struct {
	BasePageData
	*Entry
}

// projectHandler renders one project's page.
func projectHandler(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimPrefix(r.URL.Path, "/projects/")
	for _, e := range allEntries() {
		if e.Slug == slug {
			if err := templates.ExecuteTemplate(w, "project.html", ProjectPageData{BasePageData{CurrentPage: "projects"}, e}); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
	}
	notFound(w, r)
}
