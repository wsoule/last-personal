package main

import (
	"os"
	"path/filepath"
	"strings"
)

// WorkItem is one project on the home page.
type WorkItem struct {
	Name    string
	Slug    string
	Tagline string // what the line beside the name doesn't say
	URL     string
	// Image is the preview screenshot's path under static/, set only when
	// the file exists so a missing screenshot falls back to a text card.
	Image string
}

// Domain is the link text for the project's page: its address without the
// scheme or a trailing slash.
func (w WorkItem) Domain() string {
	_, address, _ := strings.Cut(w.URL, "://")
	return strings.TrimSuffix(address, "/")
}

// previewDir holds one screenshot per project, named <slug>.webp.
const previewDir = "previews"

// workItems returns the main projects in display order.
func workItems() []WorkItem {
	items := []WorkItem{
		{
			Name: "Dispatch",
			Slug: "dispatch",
			URL:  "https://dispatch.foo",
		},
		{
			Name: "Loggit",
			Slug: "loggit",
			URL:  "https://useloggit.app",
		},
		{
			Name:    "ConcessionEasy",
			Slug:    "concessioneasy",
			Tagline: "Works offline, on every volunteer's own phone.",
			URL:     "https://concessioneasy.com",
		},
		{
			Name: "Rankodex",
			Slug: "rankodex",
			URL:  "https://rankodex.com",
		},
		{
			Name:    "Minutes of Zen",
			Slug:    "minsofzen",
			Tagline: "About 500 subscriptions moved, with no downtime.",
			URL:     "https://minsofzen.com",
		},
		{
			Name:    "Pocketbound",
			Slug:    "pocketbound",
			Tagline: "3½ × 5½ inches, split at chapter breaks.",
			URL:     "https://pocketbound.store",
		},
	}

	return withPreviews(items)
}

// personalApps returns the tools built for my own use. One with no URL is private or unreleased and renders without a link.
func personalApps() []WorkItem {
	items := []WorkItem{
		{
			Name:    "Life",
			Slug:    "life",
			Tagline: "Tasks, notes, calendar and chat in one app.",
		},
		{
			Name:    "Write",
			Slug:    "write",
			Tagline: "One window, one column of text, nothing else in the way.",
			URL:     "https://github.com/wsoule/Write",
		},
		{
			Name:    "Morning Brief",
			Slug:    "morning-brief",
			Tagline: "Morning Brew, 1440 and TLDR, with the ads cut and the weather on the front page.",
		},
		{
			Name:    "Offscript",
			Slug:    "offscript",
			Tagline: "Go off script and it waits.",
			URL:     "https://offscript.up.railway.app",
		},
		{
			Name:    "Slides for iPad",
			Slug:    "slides",
			Tagline: "Exports to PDF, PNG and PowerPoint.",
		},
		{
			Name:    "Excalidraw fork",
			Slug:    "excalidraw",
			Tagline: "Excalidraw with a presentation mode.",
			URL:     "https://wsoule.github.io/excalidraw/",
		},
		{
			Name:    "devsweep",
			Slug:    "devsweep",
			Tagline: "Dev servers and old worktrees, gone.",
		},
		{
			Name:    "jev-downloads",
			Slug:    "jev-downloads",
			Tagline: "Nothing moves until I click.",
		},
	}
	return withPreviews(items)
}

// withPreviews sets Image on each project whose screenshot exists.
func withPreviews(items []WorkItem) []WorkItem {
	for i := range items {
		rel := filepath.ToSlash(filepath.Join(previewDir, items[i].Slug+".webp"))
		if _, err := os.Stat(filepath.Join("static", rel)); err == nil {
			items[i].Image = rel
		}
	}
	return items
}
