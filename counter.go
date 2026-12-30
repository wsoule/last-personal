package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CounterData represents data passed to counter partial template
type CounterData struct {
	Count       int
	TotalClicks int
}

// isHTMXRequest checks if the request came from HTMX
func isHTMXRequest(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

// Counter represents a counter document in MongoDB
type Counter struct {
	ID    string `bson:"_id" json:"id"`
	Count int    `bson:"count" json:"count"`
}

// initializeCounters creates counter documents if they don't exist
func initializeCounters() {
	ctx := context.Background()
	countersCollection := db.Collection("counters")

	// Initialize webhook counter
	_, err := countersCollection.UpdateOne(
		ctx,
		bson.M{"_id": "webhook"},
		bson.M{"$setOnInsert": bson.M{"count": 0}},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		log.Println("Error initializing webhook counter:", err)
	}

	// Initialize page view counter
	_, err = countersCollection.UpdateOne(
		ctx,
		bson.M{"_id": "pageviews"},
		bson.M{"$setOnInsert": bson.M{"count": 0}},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		log.Println("Error initializing pageview counter:", err)
	}

	// Initialize total clicks counter
	_, err = countersCollection.UpdateOne(
		ctx,
		bson.M{"_id": "totalClicks"},
		bson.M{"$setOnInsert": bson.M{"count": 0}},
		options.Update().SetUpsert(true),
	)
	if err != nil {
		log.Println("Error initializing total clicks counter:", err)
	}
}

// maxPresses is how many presses one save may carry.
const maxPresses = 100

// counting keeps the two counters moving together, so a bigger number of
// clicks always means a newer count.
var counting sync.Mutex

// press adds presses to the counter and the clicks, and tells every open page.
func press(ctx context.Context, up, down int) (CounterUpdate, error) {
	var now CounterUpdate
	counting.Lock()
	defer counting.Unlock()
	var err error
	if now.Count, err = addToCount(ctx, "webhook", up-down); err != nil {
		return now, err
	}
	if now.TotalClicks, err = addToCount(ctx, "totalClicks", up+down); err != nil {
		return now, err
	}
	if hub != nil {
		go func() { hub.broadcast <- now }()
	}
	return now, nil
}

// countHandler saves the presses a page has collected.
func countHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Browsers say when a request comes from some other site's page.
	if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	up, errUp := strconv.Atoi(r.FormValue("up"))
	down, errDown := strconv.Atoi(r.FormValue("down"))
	if errUp != nil || errDown != nil || up < 0 || down < 0 || up > maxPresses || down > maxPresses || up+down == 0 || up+down > maxPresses {
		http.Error(w, "Invalid presses", http.StatusBadRequest)
		return
	}
	answerPress(w, r, up, down)
}

// stepHandler moves the counter by one press, for anything that isn't the page.
// A page from before /count is told to reload for the new buttons.
func stepHandler(up, down int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if isHTMXRequest(r) {
			w.Header().Set("HX-Refresh", "true")
		}
		answerPress(w, r, up, down)
	}
}

func answerPress(w http.ResponseWriter, r *http.Request, up, down int) {
	// Finish even if the visitor leaves, or half a press could be saved.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), numbersTimeout)
	defer cancel()
	now, err := press(ctx, up, down)
	if err != nil {
		log.Println("Error saving presses:", err)
		http.Error(w, "Error saving", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(now)
}
