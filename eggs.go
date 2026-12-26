package main

import (
	"context"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// The small surprises on the site. Two of them keep a count that every visitor
// shares, stored beside the page views in the counters collection.
const (
	troutCaught  = "troutCaught"
	respectsPaid = "respectsPaid"
)

const (
	// tallyPerVisitor is how much one visitor can add to one count in a day.
	tallyPerVisitor = 25
	// tallyPerDay is how much everyone together can add to one count in a day,
	// in case someone turns up with a great many addresses.
	tallyPerDay = 2000
)

// tallyLimit remembers what each visitor has added today. It starts over with
// each new day, so it never grows for long.
type tallyLimit struct {
	mu   sync.Mutex
	day  string
	used map[string]int
}

var tallies tallyLimit

// allow reports whether this visitor may add one more to the named count, and
// uses up one of their turns if so.
func (l *tallyLimit) allow(count, visitor string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if day := now.UTC().Format(time.DateOnly); day != l.day {
		l.day, l.used = day, map[string]int{}
	}
	mine := count + " " + visitor
	if l.used[count] >= tallyPerDay || l.used[mine] >= tallyPerVisitor {
		return false
	}
	l.used[count]++
	l.used[mine]++
	return true
}

// visitorAddress names the visitor for the daily limit. Railway sets X-Real-IP
// itself; X-Forwarded-For is left out because a script can write its own. One
// home usually holds a whole /64 of IPv6 addresses, so those count as one.
func visitorAddress(r *http.Request) string {
	raw := r.Header.Get("X-Real-IP")
	if raw == "" {
		raw = r.RemoteAddr
	}
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		port, err := netip.ParseAddrPort(raw)
		if err != nil {
			return raw
		}
		addr = port.Addr()
	}
	addr = addr.Unmap()
	if addr.Is6() {
		if home, err := addr.WithZone("").Prefix(64); err == nil {
			return home.String()
		}
	}
	return addr.String()
}

// addToCount adds one to a shared count, creating it the first time, and
// returns the new total. Adding nothing only reads it.
var addToCount = func(ctx context.Context, id string, n int) (int, error) {
	var c Counter
	err := db.Collection("counters").FindOneAndUpdate(ctx,
		bson.M{"_id": id},
		bson.M{"$inc": bson.M{"count": n}},
		options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
	).Decode(&c)
	return c.Count, err
}

// tallyHandler adds one to a shared count and answers with the total. Past the
// daily limit it still answers, but the total stays where it was.
func tallyHandler(id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		// Browsers say when a request comes from some other site's page.
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		add := 0
		if tallies.allow(id, visitorAddress(r), time.Now()) {
			add = 1
		}
		total, err := addToCount(r.Context(), id, add)
		if err != nil {
			log.Printf("Error adding to %s: %v", id, err)
			http.Error(w, "Error saving", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		json.NewEncoder(w).Encode(map[string]int{"count": total})
	}
}

// isNight reports whether the sun is down in the middle of Michigan. It is the
// usual short formula for the sun's height, good to within a few minutes.
func isNight(now time.Time) bool {
	const lat, lon = 43.4, -84.6
	rad := math.Pi / 180
	days := now.Sub(time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)).Hours() / 24

	anomaly := (357.529 + 0.98560028*days) * rad
	long := (280.459+0.98564736*days)*rad + (1.915*math.Sin(anomaly)+0.020*math.Sin(2*anomaly))*rad
	tilt := 23.439 * rad
	declination := math.Asin(math.Sin(tilt) * math.Sin(long))
	ascension := math.Atan2(math.Cos(tilt)*math.Sin(long), math.Cos(long))
	sidereal := (280.46062 + 360.98564737*days + lon) * rad

	height := math.Asin(math.Sin(lat*rad)*math.Sin(declination) +
		math.Cos(lat*rad)*math.Cos(declination)*math.Cos(sidereal-ascension))
	return height < -0.833*rad // the top edge of the sun is below the horizon
}

// notFound shows the fishing page for a bad link. Anything that isn't a person
// opening a page gets the plain answer.
func notFound(w http.ResponseWriter, r *http.Request) {
	if !strings.Contains(r.Header.Get("Accept"), "text/html") {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	if err := templates.ExecuteTemplate(w, "404.html", BasePageData{CurrentPage: "404"}); err != nil {
		log.Println("Error rendering the 404 page:", err)
	}
}
