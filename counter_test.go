package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCountSavesEveryPress(t *testing.T) {
	stored, saved := map[string]int{"webhook": 40, "totalClicks": 500}, addToCount
	addToCount = func(_ context.Context, id string, n int) (int, error) { stored[id] += n; return stored[id], nil }
	t.Cleanup(func() { addToCount = saved })

	send := func(form, site string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/count", strings.NewReader(form))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", site)
		w := httptest.NewRecorder()
		countHandler(w, r)
		return w
	}

	var now CounterUpdate
	if err := json.Unmarshal(send("up=12&down=3", "same-origin").Body.Bytes(), &now); err != nil {
		t.Fatal(err)
	}
	if now.Count != 49 || now.TotalClicks != 515 {
		t.Errorf("12 up and 3 down from 40 and 500 gave %+v, want 49 and 515", now)
	}
	for _, bad := range []string{"", "up=0&down=0", "up=-1&down=0", "up=101&down=0", "up=60&down=60", "up=x&down=1"} {
		if w := send(bad, "same-origin"); w.Code != http.StatusBadRequest {
			t.Errorf("%q: status = %d, want 400", bad, w.Code)
		}
	}
	if w := send("up=1&down=0", "cross-site"); w.Code != http.StatusForbidden {
		t.Errorf("another site's page: status = %d, want 403", w.Code)
	}
	if stored["webhook"] != 49 || stored["totalClicks"] != 515 {
		t.Errorf("a refused save still counted: %v", stored)
	}
}
