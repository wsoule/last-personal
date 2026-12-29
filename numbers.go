package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	// numbersPatience is how long the home page waits for its numbers. The
	// database answers in a few milliseconds when it's awake; when it isn't,
	// the page goes out without them and asks for them again (numbersHandler).
	numbersPatience = 250 * time.Millisecond
	// numbersTimeout covers a database that has to wake up first.
	numbersTimeout = 30 * time.Second
)

// HomeNumbers is everything on the home page that lives in MongoDB.
type HomeNumbers struct {
	Count       int
	TotalClicks int
	PageViews   int
	Quotes      []Quote
}

// readNumbers adds views to the page views and reads the rest, all at once.
func readNumbers(ctx context.Context, views int) (*HomeNumbers, error) {
	var n HomeNumbers
	counters := db.Collection("counters")
	count := func(id string, to *int) func() error {
		return func() error {
			var c Counter
			err := counters.FindOne(ctx, bson.M{"_id": id}).Decode(&c)
			*to = c.Count
			return err
		}
	}
	reads := []func() error{
		count("webhook", &n.Count),
		count("totalClicks", &n.TotalClicks),
		func() (err error) {
			n.PageViews, err = addToCount(ctx, "pageviews", views)
			return err
		},
		func() error {
			cursor, err := db.Collection("quotes").Find(ctx, bson.M{}, options.Find().SetSort(bson.D{{Key: "timestamp", Value: -1}}))
			if err != nil {
				return err
			}
			err = cursor.All(ctx, &n.Quotes)
			n.Quotes = showing(n.Quotes)
			return err
		},
	}
	errs := make([]error, len(reads))
	var wg sync.WaitGroup
	for i, read := range reads {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = read()
		}()
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return &n, nil
}

// numbersNow counts a page view and returns the numbers, or nil if they aren't
// in soon. The view still gets counted once the database wakes.
func numbersNow() *HomeNumbers {
	in := make(chan *HomeNumbers, 1)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), numbersTimeout)
		defer cancel()
		n, err := readNumbers(ctx, 1)
		if err != nil {
			log.Println("Error reading the home page's numbers:", err)
		}
		in <- n
	}()
	select {
	case n := <-in:
		return n
	case <-time.After(numbersPatience):
		return nil
	}
}

// numbersHandler answers a home page that went out without its numbers. The
// parts swap themselves into place.
func numbersHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), numbersTimeout)
	defer cancel()
	n, err := readNumbers(ctx, 0)
	if err != nil {
		log.Println("Error reading the late numbers:", err)
		http.Error(w, "No numbers yet", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, "late-numbers", n); err != nil {
		log.Println("Error rendering the late numbers:", err)
	}
}
