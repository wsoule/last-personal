package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

const sampleLogs = `{"username":"turkey","logs":[
 {"title":"Half a book","status":"in_progress","enjoyment":null,"completedAt":null,"loggedAt":"2026-12-25T01:00:00Z"},
 {"title":"A new show","url":"https://useloggit.app/media/new","coverImage":"javascript:alert(1)","status":"completed","enjoyment":67.4,"completedAt":"2026-12-24T02:25:54.910Z"},
 {"title":"An older film","url":"https://elsewhere.example/","coverImage":"https://image.tmdb.org/t/p/w500/a.jpg","status":"completed","enjoyment":100,"completedAt":"2026-06-24T17:26:56.788Z"},
 {"title":"Never rated","coverImage":null,"status":"completed","enjoyment":null,"completedAt":"2025-01-02T12:00:00Z"}
]}`

func TestParseLogs(t *testing.T) {
	logs, err := parseLogs([]byte(sampleLogs))
	if err != nil || len(logs) != 3 {
		t.Fatalf("got %v, %v; want the three finished titles", logs, err)
	}
	if logs[0].Title != "A new show" || logs[1].Title != "An older film" {
		t.Errorf("want Loggit's order, got %q then %q", logs[0].Title, logs[1].Title)
	}
	if logs[0].Cover != "" || logs[1].Cover != "https://image.tmdb.org/t/p/w342/a.jpg" {
		t.Errorf("covers = %q, %q", logs[0].Cover, logs[1].Cover)
	}
	if logs[0].Rating != 67 || logs[2].Rated {
		t.Errorf("ratings read wrong: %+v", logs)
	}
	if got := logs[0].FinishedOn(); !strings.HasPrefix(got, "Dec 23") {
		t.Errorf("FinishedOn = %q, want Michigan's day, Dec 23", got)
	}
	if logs[0].Link != "https://useloggit.app/media/new" || logs[1].Link != loggitSite {
		t.Errorf("links = %q, %q; want only Loggit's own", logs[0].Link, logs[1].Link)
	}
}

func TestLoggitShelfNeverWaitsAndEmptiesWhenLoggitIsDown(t *testing.T) {
	clock := time.Unix(1000, 0)
	answers := make(chan error)
	s := &loggitShelf[[]LoggitLog]{first: make(chan struct{}), now: func() time.Time { return clock }, fetch: func() ([]LoggitLog, error) {
		if err := <-answers; err != nil {
			return nil, err
		}
		return []LoggitLog{{Title: "A film"}}, nil
	}}
	settle := func(err error) {
		answers <- err
		for {
			s.mu.Lock()
			done := !s.filling
			s.mu.Unlock()
			if done {
				return
			}
			time.Sleep(time.Millisecond)
		}
	}

	if got := s.Value(); len(got) != 0 {
		t.Fatalf("first look = %v, want nothing yet", got)
	}
	settle(nil)
	if got := s.Value(); len(got) != 1 {
		t.Fatalf("after a good answer = %v", got)
	}
	clock = clock.Add(loggitTTL)
	if got := s.Value(); len(got) != 1 {
		t.Fatalf("while refreshing = %v, want the old logs", got)
	}
	settle(errors.New("down"))
	if got := s.Value(); len(got) != 0 {
		t.Fatalf("after a failure = %v, want none", got)
	}
}

func TestLoggitShelfWaitsForTheFirstAnswerButNotForLong(t *testing.T) {
	answer := make(chan struct{})
	s := &loggitShelf[[]LoggitLog]{first: make(chan struct{}), now: time.Now, fetch: func() ([]LoggitLog, error) {
		<-answer
		return []LoggitLog{{Title: "A film"}}, nil
	}}
	s.Value()
	start := time.Now()
	s.Wait(20 * time.Millisecond)
	if took := time.Since(start); took < 20*time.Millisecond || took > time.Second {
		t.Fatalf("waited %v for a silent Loggit", took)
	}
	close(answer)
	s.Wait(5 * time.Second)
	if got := s.Value(); len(got) != 1 {
		t.Fatalf("after the first answer = %v", got)
	}
}

func TestServeStopsCleanly(t *testing.T) {
	stop, sleep := context.WithCancel(context.Background())
	ended := make(chan error, 1)
	go func() { ended <- serve(stop, &http.Server{Addr: "127.0.0.1:0"}) }()
	time.Sleep(20 * time.Millisecond)
	sleep()
	select {
	case err := <-ended:
		if err != nil {
			t.Errorf("stopping gave %v, want nil", err)
		}
	case <-time.After(3 * time.Second):
		t.Error("still running after being asked to stop")
	}
}

func TestNobodyToShow(t *testing.T) {
	if got := newLoggitShelf("", loggitLogsPage, parseLogs).Value(); got != nil {
		t.Errorf("got %v, want nothing", got)
	}
}
