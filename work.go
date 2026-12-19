package main

import (
	"os"
	"path/filepath"
)

// WorkItem is one slide in the homepage work carousel.
type WorkItem struct {
	Name    string
	Slug    string
	Tagline string
	URL     string
	// Image is the preview screenshot's path under static/, set only when
	// the file exists so a missing screenshot falls back to a text card.
	Image string
}

// previewDir holds one screenshot per slide, named <slug>.jpg.
const previewDir = "previews"

// workItems returns the carousel slides in display order.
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
			Tagline: "Contract work for a Zentangle studio: a store for drawing kits, a monthly subscription box, classes and free beginner tutorials.",
			URL:     "https://minsofzen.com",
		},
		{
			Name:    "Pocketbound",
			Slug:    "pocketbound",
			Tagline: "Pocket size volumes, 3½ × 5½ inches, bound by hand. Whole books split at chapter breaks.",
			URL:     "https://pocketbound.store",
		},
	}

	for i := range items {
		rel := filepath.ToSlash(filepath.Join(previewDir, items[i].Slug+".jpg"))
		if _, err := os.Stat(filepath.Join("static", rel)); err == nil {
			items[i].Image = rel
		}
	}
	return items
}
