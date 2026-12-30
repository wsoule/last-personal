package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/mongo/options"
)

// viewHome renders the home page and fails if it takes longer than limit.
func viewHome(t *testing.T, limit time.Duration) string {
	t.Helper()
	w := httptest.NewRecorder()
	done := make(chan struct{})
	start := time.Now()
	go func() {
		homeHandler(w, httptest.NewRequest("GET", "/", nil))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(limit):
		t.Fatalf("home page still blocked after %v", limit)
	}
	t.Logf("home page took %v", time.Since(start))
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if !strings.Contains(w.Body.String(), `<li id="waggoner"`) || !strings.Contains(w.Body.String(), "</html>") {
		t.Fatal("home page is not complete")
	}
	return w.Body.String()
}

const (
	stubViews  = `id="page-views">7<`
	stubCount  = `id="counter-value" data-count="7" data-clicks="7">7<`
	stubClicks = `id="total-clicks">7<`
)

// lateNumbers fetches what a page without its numbers asks for next.
func lateNumbers(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	numbersHandler(w, httptest.NewRequest("GET", "/numbers", nil))
	return w
}

const (
	asksForNumbers = `hx-get="/numbers"`
	pageLimit      = numbersPatience + 500*time.Millisecond
)

func TestHomeHealthyShowsEverything(t *testing.T) {
	parseSiteTemplates(t)
	f := startFakeMongo(t, "127.0.0.1:0")
	useMongo(t, f.addr)

	page := viewHome(t, time.Second)
	for _, want := range []string{stubViews, stubCount, stubClicks, "stub quote"} {
		if !strings.Contains(page, want) {
			t.Errorf("home page missing %q", want)
		}
	}
	if strings.Contains(page, asksForNumbers) {
		t.Error("a complete page still asks for its numbers")
	}
	if got := f.ops.Load(); got != 4 {
		t.Errorf("home page sent %d commands, want 4", got)
	}
}

func TestHomeGoesOutFirstAndTheNumbersFollow(t *testing.T) {
	parseSiteTemplates(t)
	f := startFakeMongo(t, "127.0.0.1:0")
	useMongo(t, f.addr)
	f.delay.Store(int64(2 * numbersPatience))

	page := viewHome(t, pageLimit)
	if !strings.Contains(page, asksForNumbers) {
		t.Error("the page doesn't ask for the numbers it went out without")
	}
	if strings.Contains(page, `data-count="0"`) || strings.Contains(page, "No quotes yet") {
		t.Error("the page claims zero instead of leaving a gap")
	}
	late := lateNumbers(t).Body.String()
	for _, want := range []string{`id="page-views" hx-swap-oob="innerHTML">7<`, stubCount, stubClicks, "stub quote"} {
		if !strings.Contains(late, want) {
			t.Errorf("the late numbers miss %q", want)
		}
	}
}

func TestHomeRendersWhenMongoRefusesThenRecovers(t *testing.T) {
	parseSiteTemplates(t)
	addr := refusedAddr(t)
	useMongo(t, addr)
	viewHome(t, pageLimit)

	startFakeMongo(t, addr)
	if late := lateNumbers(t).Body.String(); !strings.Contains(late, stubCount) {
		t.Error("the counter is missing once MongoDB is back")
	}
}

func TestHomeRendersWhenMongoHangsThenRecovers(t *testing.T) {
	parseSiteTemplates(t)
	f := startFakeMongo(t, "127.0.0.1:0")
	useMongo(t, f.addr)
	viewHome(t, time.Second)

	f.hang.Store(true)
	viewHome(t, pageLimit)

	f.hang.Store(false)
	if late := lateNumbers(t).Body.String(); !strings.Contains(late, stubCount) {
		t.Error("the counter is missing once MongoDB answers again")
	}
}

func TestLateNumbersAreAnErrorWhenMongoIsDown(t *testing.T) {
	parseSiteTemplates(t)
	useMongo(t, refusedAddr(t), options.Client().SetServerSelectionTimeout(100*time.Millisecond))
	if w := lateNumbers(t); w.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503 so the page keeps its gaps", w.Code)
	}
}

func TestWritesFailWhenMongoIsDown(t *testing.T) {
	parseSiteTemplates(t)
	// The driver's own 30s wait is shortened here only to keep the test quick.
	useMongo(t, refusedAddr(t), options.Client().SetServerSelectionTimeout(200*time.Millisecond))

	form := url.Values{"quote": {"hello"}, "name": {"Ann"}, "up": {"1"}, "down": {"0"}}.Encode()
	for path, h := range map[string]http.HandlerFunc{
		"/count":     countHandler,
		"/increment": stepHandler(1, 0),
		"/quote":     quoteHandler,
	} {
		r := httptest.NewRequest("POST", path, strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("HX-Request", "true")
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != http.StatusInternalServerError {
			t.Errorf("POST %s with MongoDB down: status = %d, want 500", path, w.Code)
		}
	}
}
