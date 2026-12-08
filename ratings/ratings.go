// Package ratings looks up the critics' and audience scores of the film,
// series or video game an article is about: IMDb and Metacritic through
// OMDb for films and series, OpenCritic and Metacritic (through RAWG) for
// games.
//
// None of these sites offers a free open API, so each provider needs its
// own key and is skipped without it: OMDB_API_KEY (omdbapi.com),
// OPENCRITIC_API_KEY (OpenCritic's API on RapidAPI), RAWG_API_KEY
// (rawg.io). Only work titles are sent, never anything about readers.
package ratings

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Rating is one score of a work.
type Rating struct {
	Source string `json:"source"` // "imdb", "metacritic", "opencritic", "rotten_tomatoes"
	Label  string `json:"label"`  // display name: "IMDb", "Metacritic"...
	// Value is the score as the site shows it ("7.8", "82", "91 %").
	Value string `json:"value"`
	// Score is the value on 100, to color and compare scores.
	Score int    `json:"score"`
	Max   int    `json:"max"`             // 10 or 100
	Count int    `json:"count,omitempty"` // votes or reviews
	Note  string `json:"note,omitempty"`  // OpenCritic tier ("Mighty"...)
	URL   string `json:"url,omitempty"`
}

// Kinds of work.
const (
	KindFilm   = "film"
	KindSeries = "series"
	KindGame   = "game"
)

// Enabled reports whether at least one provider has its key: without any,
// looking for the works of articles would cost AI calls for nothing.
func Enabled() bool {
	return omdbKey() != "" || openCriticKey() != "" || rawgKey() != ""
}

// Providers lists which providers are configured, for the logs and docs.
func Providers() []string {
	var out []string
	if omdbKey() != "" {
		out = append(out, "OMDb (IMDb, Metacritic)")
	}
	if openCriticKey() != "" {
		out = append(out, "OpenCritic")
	}
	if rawgKey() != "" {
		out = append(out, "RAWG (Metacritic jeux)")
	}
	return out
}

func omdbKey() string       { return strings.TrimSpace(os.Getenv("OMDB_API_KEY")) }
func openCriticKey() string { return strings.TrimSpace(os.Getenv("OPENCRITIC_API_KEY")) }
func rawgKey() string       { return strings.TrimSpace(os.Getenv("RAWG_API_KEY")) }

var client = &http.Client{Timeout: 15 * time.Second}

// Lookup returns the ratings of a work, trying each of its titles (the
// original one first: these databases are in English). A provider that
// fails is logged and skipped; the others still count.
func Lookup(ctx context.Context, kind string, titles []string, year int) []Rating {
	var out []Rating
	seen := map[string]bool{}
	add := func(rs []Rating) {
		for _, r := range rs {
			if !seen[r.Source] {
				seen[r.Source] = true
				out = append(out, r)
			}
		}
	}
	try := func(name string, fn func(title string) ([]Rating, error)) {
		for _, t := range titles {
			if strings.TrimSpace(t) == "" {
				continue
			}
			rs, err := fn(t)
			if err != nil {
				log.Printf("ratings: %s %q: %v", name, t, err)
				return
			}
			if len(rs) > 0 {
				add(rs)
				return
			}
		}
	}

	switch kind {
	case KindFilm, KindSeries:
		if omdbKey() != "" {
			try("omdb", func(t string) ([]Rating, error) { return omdb(ctx, kind, t, year) })
		}
	case KindGame:
		if openCriticKey() != "" {
			try("opencritic", func(t string) ([]Rating, error) { return openCritic(ctx, t) })
		}
		if rawgKey() != "" {
			try("rawg", func(t string) ([]Rating, error) { return rawg(ctx, t, year) })
		}
	}
	return out
}

// sameTitle tells whether a database's title is the one looked for: equal
// once case, accents, punctuation and trademark signs are ignored. It is
// strict on purpose: "Dune" must not get the scores of "Dune: Part Two".
func sameTitle(found, wanted string) bool {
	return Fold(found) != "" && Fold(found) == Fold(wanted)
}

// Fold lowers case, removes accents, trademark signs and punctuation, and
// keeps single spaces.
func Fold(s string) string {
	var b strings.Builder
	space := false
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		case r == '™' || r == '®' || r == '\'' || r == '’':
		default:
			space = true
		}
	}
	return b.String()
}

// slug turns a title into the URL form sites use ("elden-ring").
func slug(s string) string { return strings.ReplaceAll(Fold(s), " ", "-") }
