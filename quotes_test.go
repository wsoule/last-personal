package main

import (
	"testing"
	"time"
)

func TestTakenDownQuotesStayOffThePage(t *testing.T) {
	at := func(s string) Quote {
		when, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return Quote{Quote: s, Timestamp: when}
	}
	got := showing([]Quote{
		at("2026-12-29T21:31:00Z"),
		at("2026-12-29T21:30:20Z"),
		at("2026-12-29T21:29:59Z"),
		at("2026-12-29T20:48:00Z"),
		at("2026-12-29T20:47:17Z"),
		at("2026-12-29T15:47:05-05:00"),
		at("2026-12-29T20:46:17Z"),
		at("2026-12-29T20:45:59Z"),
		at("2026-11-10T13:34:00Z"),
	})
	want := []string{"2026-12-29T21:31:00Z", "2026-12-29T21:29:59Z", "2026-12-29T20:48:00Z", "2026-12-29T20:45:59Z", "2026-11-10T13:34:00Z"}
	if len(got) != len(want) {
		t.Fatalf("showing %d quotes, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if got[i].Quote != want[i] {
			t.Errorf("quote %d is %s, want %s", i, got[i].Quote, want[i])
		}
	}
}

func TestAQuoteWithTheOldLinkStaysOff(t *testing.T) {
	got := showing([]Quote{{Quote: "Sign up at HydrogenPR.dev"}, {Quote: "Hello friend"}})
	if len(got) != 1 || got[0].Quote != "Hello friend" {
		t.Errorf("showing = %+v, want only the greeting", got)
	}
}
