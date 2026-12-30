package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// What Jev made of a quote. Only approved quotes show, along with the ones from
// before Jev, which have no status. To overrule Jev, change the quote's status
// in the database.
const (
	quoteApproved = "approved"
	quoteDenied   = "denied"
	quoteUnsure   = "unsure"
	quoteWaiting  = "waiting" // Jev hasn't answered; catchUpQuotes asks again
)

const (
	maxQuoteLength = 500
	maxNameLength  = 80
)

var jev jevClient

// Quote represents a quote document in MongoDB
type Quote struct {
	Name      string             `bson:"name" json:"name"`
	Quote     string             `bson:"quote" json:"quote"`
	Timestamp time.Time          `bson:"timestamp" json:"timestamp"`
	Status    string             `bson:"status,omitempty" json:"-"`
	Scores    map[string]float64 `bson:"scores,omitempty" json:"-"` // Jev's, by fault
}

// takenDown lists stretches of time whose quotes stay in the database but off
// the page. Delete a line to bring its quotes back.
var takenDown = []struct{ from, until time.Time }{
	{time.Date(2026, 12, 29, 20, 46, 0, 0, time.UTC), time.Date(2026, 12, 29, 20, 48, 0, 0, time.UTC)}, // three quotes
	{time.Date(2026, 12, 29, 21, 30, 0, 0, time.UTC), time.Date(2026, 12, 29, 21, 31, 0, 0, time.UTC)}, // one quote
}

// oldLink is a site that has shut down. A quote that sends people there stays
// in the database but off the page.
const oldLink = "hydrogenpr.dev"

// showing drops the quotes that were taken down or that Jev didn't approve.
func showing(quotes []Quote) []Quote {
	return slices.DeleteFunc(quotes, func(q Quote) bool {
		if q.Status != "" && q.Status != quoteApproved {
			return true
		}
		if strings.Contains(strings.ToLower(q.Quote), oldLink) {
			return true
		}
		for _, t := range takenDown {
			if !q.Timestamp.Before(t.from) && q.Timestamp.Before(t.until) {
				return true
			}
		}
		return false
	})
}

// plain puts text on one line and drops characters nobody can see, so Jev
// reads exactly what the page would show.
func plain(s string) string {
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case unicode.IsPrint(r), r == '\u200d': // the joiner inside emoji
			return r
		}
		return -1
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// catchUpQuotes asks Jev about quotes that came in while it couldn't answer.
// It runs at every start, which is often: the host puts an idle site to sleep.
func catchUpQuotes(ctx context.Context) error {
	if jev.key == "" {
		return nil
	}
	collection := db.Collection("quotes")
	cursor, err := collection.Find(ctx, bson.M{"status": quoteWaiting}, options.Find().SetSort(bson.D{{Key: "timestamp", Value: 1}}).SetLimit(20))
	if err != nil {
		return err
	}
	var waiting []struct {
		ID    primitive.ObjectID `bson:"_id"`
		Quote `bson:",inline"`
	}
	if err := cursor.All(ctx, &waiting); err != nil {
		return err
	}
	var errs []error
	for _, q := range waiting {
		status, scores, err := jev.Judge(ctx, q.Name, q.Quote.Quote)
		if err == nil {
			_, err = collection.UpdateOne(ctx, bson.M{"_id": q.ID, "status": quoteWaiting}, bson.M{"$set": bson.M{"status": status, "scores": scores}})
		}
		errs = append(errs, err)
	}
	return errors.Join(errs...)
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

	quoteText := plain(r.FormValue("quote"))
	name := plain(r.FormValue("name"))

	if quoteText == "" {
		http.Error(w, "Quote cannot be empty", http.StatusBadRequest)
		return
	}

	if utf8.RuneCountInString(quoteText) > maxQuoteLength || utf8.RuneCountInString(name) > maxNameLength {
		http.Error(w, "Too long", http.StatusBadRequest)
		return
	}

	if name == "" {
		name = "Unknown"
	}

	ctx := context.Background()
	status, scores, err := jev.Judge(ctx, name, quoteText)
	if err != nil {
		log.Println("A quote is waiting for Jev:", err)
	}
	quote := Quote{
		Name:      name,
		Quote:     quoteText,
		Timestamp: time.Now(),
		Status:    status,
		Scores:    scores,
	}

	quotesCollection := db.Collection("quotes")
	_, err = quotesCollection.InsertOne(ctx, quote)
	if err != nil {
		http.Error(w, "Error saving quote", http.StatusInternalServerError)
		return
	}

	// Return HTML fragment for HTMX, redirect for regular form submission
	if isHTMXRequest(r) {
		w.Header().Set("Content-Type", "text/html")
		err := templates.ExecuteTemplate(w, "quote-answer", quote)
		if err != nil {
			log.Println("Error executing quote template:", err)
			http.Error(w, "Template error", http.StatusInternalServerError)
		}
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
