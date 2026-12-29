package main

import (
	"context"
	"log"
	"net/http"
	"slices"
	"time"
)

// Quote represents a quote document in MongoDB
type Quote struct {
	Name      string    `bson:"name" json:"name"`
	Quote     string    `bson:"quote" json:"quote"`
	Timestamp time.Time `bson:"timestamp" json:"timestamp"`
}

// takenDown lists stretches of time whose quotes stay in the database but off
// the page. Delete a line to bring its quotes back.
var takenDown = []struct{ from, until time.Time }{
	{time.Date(2026, 12, 29, 20, 46, 0, 0, time.UTC), time.Date(2026, 12, 29, 20, 48, 0, 0, time.UTC)}, // three quotes
	{time.Date(2026, 12, 29, 21, 30, 0, 0, time.UTC), time.Date(2026, 12, 29, 21, 31, 0, 0, time.UTC)}, // one quote
}

// showing drops the quotes that were taken down.
func showing(quotes []Quote) []Quote {
	return slices.DeleteFunc(quotes, func(q Quote) bool {
		for _, t := range takenDown {
			if !q.Timestamp.Before(t.from) && q.Timestamp.Before(t.until) {
				return true
			}
		}
		return false
	})
}

// quoteHandler handles quote submission requests
func quoteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Error parsing form", http.StatusBadRequest)
		return
	}

	quoteText := r.FormValue("quote")
	name := r.FormValue("name")

	if quoteText == "" {
		http.Error(w, "Quote cannot be empty", http.StatusBadRequest)
		return
	}

	if name == "" {
		name = "Unknown"
	}

	quote := Quote{
		Name:      name,
		Quote:     quoteText,
		Timestamp: time.Now(),
	}

	ctx := context.Background()
	quotesCollection := db.Collection("quotes")
	_, err = quotesCollection.InsertOne(ctx, quote)
	if err != nil {
		http.Error(w, "Error saving quote", http.StatusInternalServerError)
		return
	}

	// Return HTML fragment for HTMX, redirect for regular form submission
	if isHTMXRequest(r) {
		w.Header().Set("Content-Type", "text/html")
		err := templates.ExecuteTemplate(w, "quote-item", quote)
		if err != nil {
			log.Println("Error executing quote template:", err)
			http.Error(w, "Template error", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
