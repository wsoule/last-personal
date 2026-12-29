package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	loggitSite = "https://useloggit.app"
	loggitAPI  = "https://api.useloggit.app"

	// loggitUser is whose taste matrix the home page shows. Empty means nobody's,
	// and the section stays off the page.
	loggitUser = "turkey"

	loggitTTL      = 15 * time.Minute // how long a good answer is kept
	loggitRetry    = time.Minute      // how soon to ask again after a bad one
	loggitPatience = 12 * time.Second // the longest a late matrix is waited for
)

// loggitTitle is how Loggit's public API describes a title.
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

// covers are the cover in two sizes: a small one for the whole matrix, and a
// larger one for up close. Hosts with one size give the one they have.
func (t loggitTitle) covers() (small, big string) {
	if !strings.HasPrefix(t.Cover, "https://") {
		return "", ""
	}
	small = strings.NewReplacer("/t/p/w500/", "/t/p/w92/", "/t_cover_big/", "/t_cover_small/", "-L.jpg", "-M.jpg").Replace(t.Cover)
	return small, strings.Replace(t.Cover, "/t/p/w500/", "/t/p/w342/", 1)
}

// loggitShelf holds the latest matrix. Asking for it never waits: a stale shelf
// is refilled in the background, and one that can't be refilled is emptied,
// which takes the section off the page.
type loggitShelf struct {
	mu      sync.Mutex
	matrix  *LoggitMatrix
	due     time.Time
	filling bool
	first   chan struct{} // closed once the first answer is in, good or bad

	now   func() time.Time
	fetch func() (*LoggitMatrix, error)
}

// Matrix is what's on the shelf, or nil when it's empty.
func (s *loggitShelf) Matrix() *LoggitMatrix {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.filling && !s.now().Before(s.due) {
		s.filling = true
		go s.fill()
	}
	return s.matrix
}

// Answered reports whether the first answer is in.
func (s *loggitShelf) Answered() bool {
	if s == nil {
		return true
	}
	select {
	case <-s.first:
		return true
	default:
		return false
	}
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
	matrix, err := s.fetch()
	wait := loggitTTL
	if err != nil {
		log.Println("Error refreshing the Loggit matrix:", err)
		matrix, wait = nil, loggitRetry
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matrix, s.due, s.filling = matrix, s.now().Add(wait), false
	select {
	case <-s.first:
	default:
		close(s.first)
	}
}

// newLoggitShelf keeps user's public matrix. It returns nil, an always empty
// shelf, when user is empty. LOGGIT_API points a local copy of the site at a
// stand-in.
func newLoggitShelf(user string) *loggitShelf {
	if user == "" {
		return nil
	}
	api := os.Getenv("LOGGIT_API")
	if api == "" {
		api = loggitAPI
	}
	address := api + "/v1/users/" + url.PathEscape(user) + "/matrix"
	return &loggitShelf{first: make(chan struct{}), now: time.Now, fetch: func() (*LoggitMatrix, error) { return fetchMatrix(address) }}
}

func fetchMatrix(address string) (*LoggitMatrix, error) {
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Get(address)
	if err != nil {
		return nil, fmt.Errorf("fetching the loggit matrix: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("loggit returned status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return nil, fmt.Errorf("reading the loggit matrix: %w", err)
	}
	return parseMatrix(body)
}
