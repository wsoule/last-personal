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
	if !strings.Contains(w.Body.String(), `<section id="waggoner"`) || !strings.Contains(w.Body.String(), "</html>") {
		t.Fatal("home page is not complete")
	}
	return w.Body.String()
}

const (
	stubViews  = "Page views: 7<"
	stubCount  = `id="counter-value">7<`
	stubClicks = `id="total-clicks">7<`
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
	if got := f.ops.Load(); got != 5 {
		t.Errorf("home page sent %d commands, want 5", got)
	}
}

func TestHomeSlowMongoShowsWhatArrivedInTime(t *testing.T) {
	parseSiteTemplates(t)
	f := startFakeMongo(t, "127.0.0.1:0")
	useMongo(t, f.addr)
	f.delay.Store(int64(homeDataTimeout * 2 / 5)) // two of the five answers fit

	page := viewHome(t, homeDataTimeout+time.Second)
	if !strings.Contains(page, stubCount) {
		t.Error("home page dropped the counter that arrived in time")
	}
	if strings.Contains(page, "stub quote") {
		t.Error("home page has the quotes, so the deadline is not shared")
	}
}

func TestHomeRendersWhenMongoRefusesThenRecovers(t *testing.T) {
	parseSiteTemplates(t)
	addr := refusedAddr(t)
	useMongo(t, addr)
	viewHome(t, homeDataTimeout+time.Second)

	startFakeMongo(t, addr)
	if page := viewHome(t, homeDataTimeout+time.Second); !strings.Contains(page, stubViews) {
		t.Error("page views missing once MongoDB is back")
	}
}

func TestHomeRendersWhenMongoHangsThenRecovers(t *testing.T) {
	parseSiteTemplates(t)
	f := startFakeMongo(t, "127.0.0.1:0")
	useMongo(t, f.addr)
	viewHome(t, time.Second)

	f.hang.Store(true)
	viewHome(t, homeDataTimeout+time.Second)

	f.hang.Store(false)
	if page := viewHome(t, homeDataTimeout+time.Second); !strings.Contains(page, stubViews) {
		t.Error("page views missing once MongoDB answers again")
	}
}

func TestWritesFailWhenMongoIsDown(t *testing.T) {
	parseSiteTemplates(t)
	// The driver's own 30s wait is shortened here only to keep the test quick.
	useMongo(t, refusedAddr(t), options.Client().SetServerSelectionTimeout(200*time.Millisecond))

	form := url.Values{"quote": {"hello"}, "name": {"Ann"}}.Encode()
	for path, h := range map[string]http.HandlerFunc{
		"/increment": incrementHandler,
		"/decrement": decrementHandler,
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
