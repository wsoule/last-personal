package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // the server's image may not carry time zones
)

const (
	loggitSite = "https://useloggit.app"
	loggitAPI  = "https://api.useloggit.app"

	// loggitUser is whose public logs the home page shows. Empty means nobody's,
	// and the section stays off the page.
	loggitUser = "turkey"

	loggitTTL   = 15 * time.Minute // how long a good answer is kept
	loggitRetry = time.Minute      // how soon to ask again after a bad one
	// loggitStartWait is the longest a starting site holds the door for the
	// first answers.
	loggitStartWait = 2 * time.Second

	loggitShown = 6

	// Unfinished titles come too, so look past the ones shown.
	loggitLogsPage = "logs?limit=50"
)

var michigan = func() *time.Location {
	zone, err := time.LoadLocation("America/Detroit")
	if err != nil {
		return time.UTC
	}
	return zone
}()

// LoggitLog is one finished title from a public Loggit profile.
type LoggitLog struct {
	Title    string
	Link     string
	Cover    string
	Rating   int // 0 to 100
	Rated    bool
	Finished time.Time
}

// FinishedOn is the day it was logged, by Michigan's clock.
func (l LoggitLog) FinishedOn() string {
	t := l.Finished.In(michigan)
	if t.Year() != time.Now().In(michigan).Year() {
		return t.Format("Jan 2, 2006")
	}
	return t.Format("Jan 2")
}

// loggitTitle is how Loggit's public API describes a title, in both answers.
type loggitTitle struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Cover string `json:"coverImage"`
}

// link is the title's page on Loggit, or its front door if that isn't one.
func (t loggitTitle) link() string {
	if strings.HasPrefix(t.URL, loggitSite+"/") {
		return t.URL
	}
	return loggitSite
}

// cover is the cover at the size wanted: "small" for the matrix, "medium" for
// the shelf. Hosts with no smaller copy give the one they have.
func (t loggitTitle) cover(size string) string {
	if !strings.HasPrefix(t.Cover, "https://") {
		return ""
	}
	if size == "small" {
		return strings.NewReplacer("/t/p/w500/", "/t/p/w154/", "/t_cover_big/", "/t_cover_small_2x/", "-L.jpg", "-M.jpg").Replace(t.Cover)
	}
	return strings.Replace(t.Cover, "/t/p/w500/", "/t/p/w342/", 1)
}

// parseLogs reads a profile's public logs and keeps the finished ones. Loggit
// sends the latest finished first.
func parseLogs(data []byte) ([]LoggitLog, error) {
	var answer struct {
		Logs []struct {
			loggitTitle
			Status      string     `json:"status"`
			Enjoyment   *float64   `json:"enjoyment"`
			CompletedAt *time.Time `json:"completedAt"`
		} `json:"logs"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, fmt.Errorf("parsing loggit logs: %w", err)
	}

	logs := []LoggitLog{}
	for _, r := range answer.Logs {
		if r.Status != "completed" || r.CompletedAt == nil || r.Title == "" {
			continue
		}
		l := LoggitLog{Title: r.Title, Link: r.link(), Cover: r.cover("medium"), Finished: *r.CompletedAt}
		if r.Enjoyment != nil {
			l.Rating, l.Rated = int(*r.Enjoyment+.5), true
		}
		if logs = append(logs, l); len(logs) == loggitShown {
			break
		}
	}
	return logs, nil
}

// loggitShelf holds one answer from Loggit. Asking for it never waits: a stale
// shelf is refilled in the background, and one that can't be refilled is
// emptied, which takes its section off the page.
type loggitShelf[T any] struct {
	mu      sync.Mutex
	value   T
	due     time.Time
	filling bool
	first   chan struct{} // closed once the first answer is in, good or bad

	now   func() time.Time
	fetch func() (T, error)
}

// Value is what's on the shelf, or T's zero value when it's empty.
func (s *loggitShelf[T]) Value() T {
	if s == nil {
		var none T
		return none
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.filling && !s.now().Before(s.due) {
		s.filling = true
		go s.fill()
	}
	return s.value
}

// Wait returns when the first answer is in, or after limit.
func (s *loggitShelf[T]) Wait(limit time.Duration) {
	if s == nil {
		return
	}
	select {
	case <-s.first:
	case <-time.After(limit):
	}
}

func (s *loggitShelf[T]) fill() {
	value, err := s.fetch()
	wait := loggitTTL
	if err != nil {
		log.Println("Error refreshing from Loggit:", err)
		var none T
		value, wait = none, loggitRetry
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.value, s.due, s.filling = value, s.now().Add(wait), false
	select {
	case <-s.first:
	default:
		close(s.first)
	}
}

// newLoggitShelf keeps what parse makes of one of user's public pages, such as
// "matrix". It returns nil, an always empty shelf, when user is empty.
// LOGGIT_API points a local copy of the site at a stand-in.
func newLoggitShelf[T any](user, page string, parse func([]byte) (T, error)) *loggitShelf[T] {
	if user == "" {
		return nil
	}
	api := os.Getenv("LOGGIT_API")
	if api == "" {
		api = loggitAPI
	}
	address := api + "/v1/users/" + url.PathEscape(user) + "/" + page
	return &loggitShelf[T]{first: make(chan struct{}), now: time.Now, fetch: func() (T, error) {
		body, err := fetchLoggit(address)
		if err != nil {
			var none T
			return none, err
		}
		return parse(body)
	}}
}

func fetchLoggit(address string) ([]byte, error) {
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Get(address)
	if err != nil {
		return nil, fmt.Errorf("fetching from loggit: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("loggit returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return nil, fmt.Errorf("reading from loggit: %w", err)
	}
	return body, nil
}
