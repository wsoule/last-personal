package main

import (
	"bytes"
	"net/http"
	"strings"
	"testing"
	"time"
)

const sampleMatrix = `{"corners":{"respect-not-love":"Hot take","instant-classic":"Cinema","not-for-me":"Pain","guilty-pleasure":"Guilty pleasure"},
"points":[
 {"title":"Latest <film>","type":"movie","url":"https://useloggit.app/media/a","coverImage":"https://image.tmdb.org/t/p/w500/a.jpg","enjoyment":86,"quality":15,"corner":"guilty-pleasure"},
 {"title":"A game","type":"videogame","url":"javascript:alert(1)","coverImage":"https://images.igdb.com/igdb/image/upload/t_cover_big/b.jpg","enjoyment":100,"quality":73,"corner":"instant-classic"},
 {"title":"First film","type":"movie","url":"https://useloggit.app/media/c","coverImage":null,"enjoyment":-4,"quality":140,"corner":"respect-not-love"}
]}`

func TestParseMatrix(t *testing.T) {
	m, err := parseMatrix([]byte(sampleMatrix))
	if err != nil || len(m.Points) != 3 {
		t.Fatalf("got %+v, %v; want three points", m, err)
	}
	first, game, latest := m.Points[0], m.Points[1], m.Points[2]
	if first.Title != "First film" || latest.Title != "Latest <film>" {
		t.Errorf("want the latest last, so it's drawn on top; got %q then %q", first.Title, latest.Title)
	}
	if first.Enjoyment != 0 || first.Quality != 100 || first.Down() != 0 {
		t.Errorf("scores should stay on the plot: %+v", first)
	}
	if latest.Down() != 85 || latest.Corner != "Guilty pleasure" {
		t.Errorf("latest = %+v", latest)
	}
	if game.Link != loggitSite {
		t.Errorf("link = %q, want only Loggit's own", game.Link)
	}
	if !strings.Contains(game.Cover, "/t_cover_small/") || !strings.Contains(game.BigCover, "/t_cover_big/") ||
		!strings.Contains(latest.Cover, "/w92/") || !strings.Contains(latest.BigCover, "/w342/") {
		t.Errorf("covers for far and near: %+v, %+v", game, latest)
	}
	if len(m.Kinds) != 2 || m.Kinds[0] != (MatrixKind{"movie", "Films", 2}) || m.Kinds[1].Label != "Games" {
		t.Errorf("kinds = %+v; want only the ones there", m.Kinds)
	}
	if list := m.ByEnjoyment(); list[0].Title != "A game" || list[2].Title != "First film" {
		t.Errorf("list order = %+v", list)
	}
}

func TestEmptyMatrixIsNotShown(t *testing.T) {
	if m, err := parseMatrix([]byte(`{"corners":{},"points":[]}`)); m != nil || err != nil {
		t.Errorf("got %+v, %v; want nothing", m, err)
	}
	if _, err := parseMatrix([]byte(`<html>`)); err == nil {
		t.Error("want an error for an answer that isn't JSON")
	}
}

func TestHomeShowsTheMatrixOnlyWhenThereIsOne(t *testing.T) {
	parseSiteTemplates(t)
	render := func(m *LoggitMatrix) string {
		var page bytes.Buffer
		if err := templates.ExecuteTemplate(&page, "index.html", PageData{Matrix: m}); err != nil {
			t.Fatal(err)
		}
		return page.String()
	}
	if strings.Contains(render(nil), `id="matrix"`) {
		t.Error("an empty matrix still shows its section")
	}
	m, err := parseMatrix([]byte(sampleMatrix))
	if err != nil {
		t.Fatal(err)
	}
	page := render(m)
	for _, want := range []string{
		`style="left: 86%; top: 85%"`, `/w92/a.jpg 92w, https://image.tmdb.org/t/p/w342/a.jpg 342w"`, `data-title="Latest &lt;film&gt;"`, `>Films 2</label>`,
		`data-corner="Guilty pleasure"`, `<td>86</td><td>15</td>`, `/static/matrix.js`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Contains(page, "javascript:") || strings.Contains(page, "ZgotmplZ") {
		t.Error("the page carries an unsafe or refused value")
	}
}

func TestTheMatrixCanFollowThePage(t *testing.T) {
	parseSiteTemplates(t)
	answer := make(chan struct{})
	loggitMatrix = &loggitShelf{first: make(chan struct{}), now: time.Now, fetch: func() (*LoggitMatrix, error) {
		<-answer
		return parseMatrix([]byte(sampleMatrix))
	}}
	t.Cleanup(func() { loggitMatrix = nil })
	f := startFakeMongo(t, "127.0.0.1:0")
	useMongo(t, f.addr)

	if page := viewHome(t, time.Second); !strings.Contains(page, `hx-get="/matrix"`) || strings.Contains(page, `id="matrix"`) {
		t.Error("before Loggit answers, the page should ask for the matrix")
	}
	close(answer)
	if late := get(http.HandlerFunc(matrixHandler), "/matrix"); late.StatusCode != http.StatusOK {
		t.Errorf("late matrix: status %d", late.StatusCode)
	}
	if page := viewHome(t, time.Second); strings.Contains(page, `hx-get="/matrix"`) || !strings.Contains(page, `id="matrix"`) {
		t.Error("after Loggit answers, the page should hold the matrix itself")
	}
}
