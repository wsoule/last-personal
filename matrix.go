package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
)

// LoggitMatrix is a public taste matrix: every title placed by how much it was
// enjoyed (left to right) and how good it is (bottom to top).
type LoggitMatrix struct {
	Points []MatrixPoint // the latest placed last, so it's drawn on top
	Kinds  []MatrixKind  // the kinds of title in it, for the filter

	// What Loggit calls each corner.
	TopLeft, TopRight, BottomLeft, BottomRight string
}

// MatrixPoint is one title and its two scores, 0 to 100.
type MatrixPoint struct {
	Title     string
	Link      string
	Cover     string // small, for the whole matrix
	BigCover  string // for zooming in; the same one when the host has one size
	Kind      string
	Corner    string
	Enjoyment int
	Quality   int
}

// Down is how far from the top the point sits: the page measures downward.
func (p MatrixPoint) Down() int { return 100 - p.Quality }

// MatrixKind is one choice in the filter.
type MatrixKind struct {
	Kind  string
	Label string
	Count int
}

// The filter's order and words, the same as the app's.
var matrixKinds = []MatrixKind{
	{Kind: "movie", Label: "Films"},
	{Kind: "tv", Label: "TV"},
	{Kind: "book", Label: "Books"},
	{Kind: "videogame", Label: "Games"},
	{Kind: "boardgame", Label: "Board games"},
}

// ByEnjoyment is the points for the list under the plot, best loved first.
func (m *LoggitMatrix) ByEnjoyment() []MatrixPoint {
	points := append([]MatrixPoint(nil), m.Points...)
	sort.SliceStable(points, func(i, j int) bool {
		a, b := points[i], points[j]
		if a.Enjoyment != b.Enjoyment {
			return a.Enjoyment > b.Enjoyment
		}
		return a.Quality > b.Quality
	})
	return points
}

// parseMatrix reads a public matrix. One with nothing on it is nil.
func parseMatrix(data []byte) (*LoggitMatrix, error) {
	var answer struct {
		Corners map[string]string `json:"corners"`
		Points  []struct {
			loggitTitle
			Type      string  `json:"type"`
			Enjoyment float64 `json:"enjoyment"`
			Quality   float64 `json:"quality"`
			Corner    string  `json:"corner"`
		} `json:"points"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, fmt.Errorf("parsing loggit matrix: %w", err)
	}

	m := &LoggitMatrix{
		TopLeft:     answer.Corners["respect-not-love"],
		TopRight:    answer.Corners["instant-classic"],
		BottomLeft:  answer.Corners["not-for-me"],
		BottomRight: answer.Corners["guilty-pleasure"],
	}
	counts := map[string]int{}
	for i := len(answer.Points) - 1; i >= 0; i-- { // Loggit sends the latest first
		p := answer.Points[i]
		if p.Title == "" {
			continue
		}
		small, big := p.covers()
		m.Points = append(m.Points, MatrixPoint{
			Title:     p.Title,
			Link:      p.link(),
			Cover:     small,
			BigCover:  big,
			Kind:      p.Type,
			Corner:    answer.Corners[p.Corner],
			Enjoyment: matrixScore(p.Enjoyment),
			Quality:   matrixScore(p.Quality),
		})
		counts[p.Type]++
	}
	if len(m.Points) == 0 {
		return nil, nil
	}
	for _, k := range matrixKinds {
		if k.Count = counts[k.Kind]; k.Count > 0 {
			m.Kinds = append(m.Kinds, k)
		}
	}
	return m, nil
}

func matrixScore(score float64) int { return int(min(max(score, 0), 100) + .5) }

// matrixHandler answers a home page that went out before Loggit did. With no
// matrix to show, the answer is empty and so is its place on the page.
func matrixHandler(w http.ResponseWriter, r *http.Request) {
	loggitMatrix.Wait(loggitPatience)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if m := loggitMatrix.Matrix(); m != nil {
		if err := templates.ExecuteTemplate(w, "matrix", m); err != nil {
			log.Println("Error rendering the matrix:", err)
		}
	}
}
