package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestTallyLimitStopsOneVisitorButNotTheNext(t *testing.T) {
	var l tallyLimit
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	for i := range tallyPerVisitor {
		if !l.allow(troutCaught, "a", now) {
			t.Fatalf("turn %d refused, want %d allowed", i+1, tallyPerVisitor)
		}
	}
	if l.allow(troutCaught, "a", now) {
		t.Error("a visitor got past the daily limit")
	}
	if !l.allow(respectsPaid, "a", now) {
		t.Error("the limit on one count held back the other")
	}
	if !l.allow(troutCaught, "b", now) {
		t.Error("one visitor's limit held back another")
	}
	if !l.allow(troutCaught, "a", now.Add(24*time.Hour)) {
		t.Error("the limit didn't start over the next day")
	}
}

func TestVisitorAddressIgnoresHeadersAScriptCanWrite(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	r.Header.Set("X-Real-IP", "203.0.113.7")
	r.Header.Set("X-Forwarded-For", "198.51.100.1")
	if got := visitorAddress(r); got != "203.0.113.7" {
		t.Errorf("visitorAddress = %q, want the X-Real-IP address", got)
	}

	r.Header.Set("X-Real-IP", "2001:db8:1:2:aaaa::1")
	one := visitorAddress(r)
	r.Header.Set("X-Real-IP", "2001:db8:1:2:bbbb::9")
	if two := visitorAddress(r); one != two {
		t.Errorf("addresses in one /64 count as two visitors: %q and %q", one, two)
	}

	r.Header.Del("X-Real-IP")
	r.RemoteAddr = "192.0.2.4:5555"
	if got := visitorAddress(r); got != "192.0.2.4" {
		t.Errorf("visitorAddress = %q, want the port left off", got)
	}
}

func TestTallyHandlerCountsUpToTheLimit(t *testing.T) {
	total, saved := 0, addToCount
	addToCount = func(_ context.Context, _ string, n int) (int, error) { total += n; return total, nil }
	tallies = tallyLimit{}
	t.Cleanup(func() { addToCount = saved; tallies = tallyLimit{} })

	send := func(method, site string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/respects", nil)
		r.Header.Set("X-Real-IP", "203.0.113.7")
		r.Header.Set("Sec-Fetch-Site", site)
		w := httptest.NewRecorder()
		tallyHandler(respectsPaid)(w, r)
		return w
	}

	if w := send(http.MethodGet, "same-origin"); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET = %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
	if w := send(http.MethodPost, "cross-site"); w.Code != http.StatusForbidden {
		t.Errorf("a post from another site = %d, want %d", w.Code, http.StatusForbidden)
	}
	for range tallyPerVisitor + 10 {
		if w := send(http.MethodPost, "same-origin"); w.Code != http.StatusOK {
			t.Fatalf("POST = %d, want %d", w.Code, http.StatusOK)
		}
	}
	if total != tallyPerVisitor {
		t.Errorf("total = %d after too many posts, want %d", total, tallyPerVisitor)
	}
}

func TestIsNightInMichigan(t *testing.T) {
	michigan, err := time.LoadLocation("America/Detroit")
	if err != nil {
		t.Skip("no time zone data here")
	}
	for _, c := range []struct {
		when string
		want bool
	}{
		// Around Christmas the sun is up from a little after 8 until a little after 5.
		{"2026-12-25 07:50", true}, {"2026-12-25 08:25", false},
		{"2026-12-25 16:50", false}, {"2026-12-25 17:25", true},
		// Around the solstice it is up from about 6 until about 9:20.
		{"2026-06-21 05:40", true}, {"2026-06-21 06:15", false},
		{"2026-06-21 21:05", false}, {"2026-06-21 21:40", true},
	} {
		at, _ := time.ParseInLocation("2006-01-02 15:04", c.when, michigan)
		if got := isNight(at); got != c.want {
			t.Errorf("isNight(%s) = %v, want %v", c.when, got, c.want)
		}
	}
}

func TestBadLinksGetTheFishingPage(t *testing.T) {
	parseSiteTemplates(t)

	r := httptest.NewRequest(http.MethodGet, "/nowhere", nil)
	r.Header.Set("Accept", "text/html,*/*")
	w := httptest.NewRecorder()
	homeHandler(w, r)
	if w.Code != http.StatusNotFound || !strings.Contains(w.Body.String(), "Nothing biting here") {
		t.Errorf("GET /nowhere = %d without the fishing page", w.Code)
	}

	r.Header.Set("Accept", "image/*")
	w = httptest.NewRecorder()
	homeHandler(w, r)
	if w.Code != http.StatusNotFound || strings.Contains(w.Body.String(), "<html") {
		t.Errorf("a missing picture = %d with a whole page, want a plain 404", w.Code)
	}
}
