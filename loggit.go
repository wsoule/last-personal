package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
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
	// first answer.
	loggitStartWait = 2 * time.Second

	loggitShown   = 6
	loggitFetched = 50 // the API lists by last edit, so look past the ones shown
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

// parseLoggit reads a profile's public ratings, latest finished first. A
// profile that hides its ratings gives none.
func parseLoggit(data []byte) ([]LoggitLog, error) {
	var answer struct {
		RatingsHidden bool `json:"ratingsHidden"`
		Ratings       []struct {
			MediaID     string     `json:"mediaId"`
			Status      string     `json:"status"`
			Rating      *float64   `json:"rating"`
			CompletedAt *time.Time `json:"completedAt"`
			Media       struct {
				Title      string `json:"title"`
				CoverImage string `json:"coverImage"`
			} `json:"media"`
		} `json:"ratings"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, fmt.Errorf("parsing loggit ratings: %w", err)
	}
	if answer.RatingsHidden {
		return nil, nil
	}

	logs := []LoggitLog{}
	for _, r := range answer.Ratings {
		if r.Status != "completed" || r.CompletedAt == nil || r.MediaID == "" || r.Media.Title == "" {
			continue
		}
		l := LoggitLog{
			Title:    r.Media.Title,
			Link:     loggitSite + "/media/" + url.PathEscape(r.MediaID),
			Finished: *r.CompletedAt,
		}
		if strings.HasPrefix(r.Media.CoverImage, "https://") {
			// The covers show at about 170 pixels, so TMDB's middle size is plenty.
			l.Cover = strings.Replace(r.Media.CoverImage, "/t/p/w500/", "/t/p/w342/", 1)
		}
		if r.Rating != nil {
			l.Rating, l.Rated = int(*r.Rating+.5), true
		}
		logs = append(logs, l)
	}
	sort.SliceStable(logs, func(i, j int) bool { return logs[i].Finished.After(logs[j].Finished) })
	if len(logs) > loggitShown {
		logs = logs[:loggitShown]
	}
	return logs, nil
}

// loggitShelf holds the latest logs. Asking for them never waits on Loggit: a
// stale shelf is refilled in the background, and one that can't be refilled is
// emptied, which takes the section off the page.
type loggitShelf struct {
	mu      sync.Mutex
	logs    []LoggitLog
	due     time.Time
	filling bool
	first   chan struct{} // closed once the first answer is in, good or bad

	now   func() time.Time
	fetch func() ([]LoggitLog, error)
}

func (s *loggitShelf) Logs() []LoggitLog {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.filling && !s.now().Before(s.due) {
		s.filling = true
		go s.fill()
	}
	return s.logs
}

// Wait returns when the first answer is in, or after limit.
func (s *loggitShelf) Wait(limit time.Duration) {
	if s == nil {
		return
	}
	select {
	case <-s.first:
	case <-time.After(limit):
	}
}

func (s *loggitShelf) fill() {
	logs, err := s.fetch()
	wait := loggitTTL
	if err != nil {
		log.Println("Error refreshing Loggit logs:", err)
		logs, wait = nil, loggitRetry
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logs, s.due, s.filling = logs, s.now().Add(wait), false
	select {
	case <-s.first:
	default:
		close(s.first)
	}
}

// newLoggitShelf returns nil, an always empty shelf, when user is empty.
// LOGGIT_API points a local copy of the site at a stand-in.
func newLoggitShelf(user string) *loggitShelf {
	if user == "" {
		return nil
	}
	api := os.Getenv("LOGGIT_API")
	if api == "" {
		api = loggitAPI
	}
	address := fmt.Sprintf("%s/users/%s/media?limit=%d", api, url.PathEscape(user), loggitFetched)
	return &loggitShelf{first: make(chan struct{}), now: time.Now, fetch: func() ([]LoggitLog, error) { return fetchLoggit(address) }}
}

func fetchLoggit(address string) ([]LoggitLog, error) {
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Get(address)
	if err != nil {
		return nil, fmt.Errorf("fetching loggit ratings: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("loggit returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return nil, fmt.Errorf("reading loggit ratings: %w", err)
	}
	return parseLoggit(body)
}
