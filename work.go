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
	Tagline string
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

// WorkList is one home page section of projects. ID is the section's element
// id and prefixes each project's id, so it must be unique on the page.
type WorkList struct {
	ID    string
	Title string
	Items []WorkItem
}

// previewDir holds one screenshot per project, named <slug>.jpg.
const previewDir = "previews"

// workItems returns the main projects in display order.
func workItems() []WorkItem {
	items := []WorkItem{
		{
			Name:    "Dispatch",
			Slug:    "dispatch",
			Tagline: "Mission control for coding agents. Tasks are markdown files in your repo; each agent runs in its own scoped worktree.",
			URL:     "https://dispatch.foo",
		},
		{
			Name:    "Loggit",
			Slug:    "loggit",
			Tagline: "One library for everything you watch, read and play, rated on a taste matrix: how much you enjoyed it against how good it is.",
			URL:     "https://useloggit.app",
		},
		{
			Name:    "ConcessionEasy",
			Slug:    "concessioneasy",
			Tagline: "A concession stand register for school booster clubs. Volunteers ring up sales on their own phones; it works offline, shows the exact change, and adds every phone into one total.",
			URL:     "https://concessioneasy.com",
		},
		{
			Name:    "Rankodex",
			Slug:    "rankodex",
			Tagline: "Rank and compare thousands of statistics about countries, states, cities and counties, head to head.",
			URL:     "https://rankodex.com",
		},
		{
			Name:    "Minutes of Zen",
			Slug:    "minsofzen",
			Tagline: "Contract work: rebuilt a Zentangle studio's site on Shopify and moved all ~500 of its subscriptions over with no downtime.",
			URL:     "https://minsofzen.com",
		},
		{
			Name:    "Pocketbound",
			Slug:    "pocketbound",
			Tagline: "Pocket size volumes, 3½ × 5½ inches, bound by hand. Whole books split at chapter breaks.",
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
			Tagline: "A better notes app for working the Zettelkasten way, without all the hassle.",
		},
		{
			Name:    "Write",
			Slug:    "write",
			Tagline: "A dead-simple Markdown writing app for macOS: one window, one column of text, nothing else in the way.",
			URL:     "https://github.com/wsoule/Write",
		},
		{
			Name:    "Morning Brief",
			Slug:    "morning-brief",
			Tagline: "Every morning it prints Morning Brew, 1440 and TLDR in full as one newspaper, with the ads cut, duplicate stories merged, and the day's weather and calendar on the front page.",
		},
		{
			Name:    "Offscript",
			Slug:    "offscript",
			Tagline: "A teleprompter that follows your voice. Go off script and it waits; skip a few words and it catches up.",
			URL:     "https://offscript.up.railway.app",
		},
		{
			Name:    "Slides for iPad",
			Slug:    "slides",
			Tagline: "Slide decks drawn with Apple Pencil, with Excalidraw-style shapes. Exports to PDF, PNG and editable PowerPoint.",
		},
		{
			Name:    "Excalidraw fork",
			Slug:    "excalidraw",
			Tagline: "Excalidraw with a presentation mode: slides that replay as they were drawn, a pen and laser pointer, and video and PDF export.",
			URL:     "https://wsoule.github.io/excalidraw/",
		},
		{
			Name:    "devsweep",
			Slug:    "devsweep",
			Tagline: "Cleans up the dev servers and old worktrees my coding agents leave behind.",
		},
		{
			Name:    "jev-downloads",
			Slug:    "jev-downloads",
			Tagline: "Asks an AI model where each new download should go, and nothing moves until I click.",
		},
	}
	return withPreviews(items)
}

// withPreviews sets Image on each project whose screenshot exists.
func withPreviews(items []WorkItem) []WorkItem {
	for i := range items {
		rel := filepath.ToSlash(filepath.Join(previewDir, items[i].Slug+".jpg"))
		if _, err := os.Stat(filepath.Join("static", rel)); err == nil {
			items[i].Image = rel
		}
	}
	return items
}
