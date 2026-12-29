package main

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestLoggitShelfNeverWaitsAndEmptiesWhenLoggitIsDown(t *testing.T) {
	clock := time.Unix(1000, 0)
	answers := make(chan error)
	s := &loggitShelf{first: make(chan struct{}), now: func() time.Time { return clock }, fetch: func() (*LoggitMatrix, error) {
		if err := <-answers; err != nil {
			return nil, err
		}
		return &LoggitMatrix{}, nil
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

	if got := s.Matrix(); got != nil {
		t.Fatalf("first look = %v, want nothing yet", got)
	}
	settle(nil)
	if got := s.Matrix(); got == nil {
		t.Fatalf("after a good answer = %v", got)
	}
	clock = clock.Add(loggitTTL)
	if got := s.Matrix(); got == nil {
		t.Fatalf("while refreshing = %v, want the old matrix", got)
	}
	settle(errors.New("down"))
	if got := s.Matrix(); got != nil {
		t.Fatalf("after a failure = %v, want none", got)
	}
}

func TestLoggitShelfWaitsForTheFirstAnswerButNotForLong(t *testing.T) {
	answer := make(chan struct{})
	s := &loggitShelf{first: make(chan struct{}), now: time.Now, fetch: func() (*LoggitMatrix, error) {
		<-answer
		return &LoggitMatrix{}, nil
	}}
	s.Matrix()
	start := time.Now()
	s.Wait(20 * time.Millisecond)
	if took := time.Since(start); took < 20*time.Millisecond || took > time.Second {
		t.Fatalf("waited %v for a silent Loggit", took)
	}
	close(answer)
	s.Wait(5 * time.Second)
	if got := s.Matrix(); got == nil {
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
	if got := newLoggitShelf("").Matrix(); got != nil {
		t.Errorf("got %v, want nothing", got)
	}
}
