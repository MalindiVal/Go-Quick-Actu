// Package keywords keeps a definition and a category for the keywords of
// the articles. The definition comes from Wikipedia, since a small local
// model makes up facts about people and parties; the model only picks the
// category, and checks that the page is about what the articles mean.
//
// This is done once per keyword, apart from the analysis of each article,
// which it would slow down.
package keywords

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/lib/pq"

	"goquickactu/articledao"
	"goquickactu/db"
	"goquickactu/ia"
	"goquickactu/internal/trending"
	"goquickactu/models"
)

const (
	// maxAge is how long a definition stands: people change jobs.
	maxAge = 30 * 24 * time.Hour
	// batchSize is how many keywords one model call defines. Small, so
	// that a visitor's synthesis does not queue behind a long answer.
	batchSize = 8
	// excerptsPerKeyword and excerptRunes bound the context given for
	// each keyword.
	excerptsPerKeyword = 3
	excerptRunes       = 200
)

// Definition describes a keyword. Any field may be empty.
type Definition struct {
	Category   string `json:"category,omitempty"`
	Definition string `json:"definition,omitempty"`
	// URL is the Wikipedia page the definition comes from.
	URL string `json:"definition_url,omitempty"`
}

// Find returns the known definitions of names, keyed by trending.Key.
func Find(names []string) (map[string]Definition, error) {
	out := map[string]Definition{}
	if len(names) == 0 {
		return out, nil
	}
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}
	rows, err := conn.QueryContext(context.Background(), `
		SELECT key, category, definition, url FROM keyword_definitions
		WHERE key = ANY($1) AND (category <> '' OR definition <> '')
	`, pq.Array(keys(names)))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var key string
		var d Definition
		if err := rows.Scan(&key, &d.Category, &d.Definition, &d.URL); err != nil {
			return nil, err
		}
		out[key] = d
	}
	return out, rows.Err()
}

// Define writes the definitions of the names that have none, or an old
// one, and returns how many it wrote.
func Define(names []string) (int, error) {
	todo, err := undefined(names)
	if err != nil {
		return 0, err
	}
	return write(todo)
}

// DefineFrequent defines up to limit keywords used by at least two
// articles since `since`, the most used first.
func DefineFrequent(since time.Time, limit int) (int, error) {
	counts, err := articledao.CountArticlesByKeyword(since, time.Now())
	if err != nil {
		return 0, err
	}
	var names []string
	for k, n := range counts {
		if n >= 2 {
			names = append(names, k)
		}
	}
	sort.Slice(names, func(i, j int) bool {
		if counts[names[i]] != counts[names[j]] {
			return counts[names[i]] > counts[names[j]]
		}
		return names[i] < names[j]
	})
	todo, err := undefined(names)
	if err != nil {
		return 0, err
	}
	return write(todo[:min(limit, len(todo))])
}

// keys returns the distinct keys of names, in order.
func keys(names []string) []string {
	out := make([]string, 0, len(names))
	seen := map[string]bool{"": true}
	for _, n := range names {
		if k := trending.Key(n); !seen[k] {
			seen[k] = true
			out = append(out, k)
		}
	}
	return out
}

// undefined returns the names without a recent definition, one per key,
// except dates.
func undefined(names []string) ([]string, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}
	rows, err := conn.QueryContext(context.Background(),
		`SELECT key FROM keyword_definitions WHERE key = ANY($1) AND defined_at >= $2`,
		pq.Array(keys(names)), time.Now().Add(-maxAge))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{"": true}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			return nil, err
		}
		seen[k] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var out []string
	for _, n := range names {
		if k := trending.Key(n); !seen[k] && !isDate(k) {
			seen[k] = true
			out = append(out, n)
		}
	}
	return out, nil
}

func write(names []string) (int, error) {
	written := 0
	for start := 0; start < len(names); start += batchSize {
		n, err := writeBatch(names[start:min(start+batchSize, len(names))])
		written += n
		if err != nil {
			return written, err
		}
	}
	return written, nil
}

func writeBatch(names []string) (int, error) {
	batch := make([]ia.KeywordToClassify, len(names))
	for i, name := range names {
		articles, err := articledao.GetArticlesByKeyword(name, excerptsPerKeyword)
		if err != nil {
			return 0, err
		}
		batch[i].Keyword = spelling(name, articles)
		for _, a := range articles {
			excerpt := []rune(a.Title + " : " + a.Description)
			batch[i].Excerpts = append(batch[i].Excerpts, string(excerpt[:min(len(excerpt), excerptRunes)]))
		}
	}

	// Without Wikipedia nothing is stored: the next call tries again.
	pages, proper, err := lookUpBatch(batch)
	if err != nil {
		return 0, err
	}
	for i := range batch {
		batch[i].Definition = pages[i].Definition
	}
	classes, err := ia.ClassifyKeywords(batch)
	if err != nil {
		return 0, err
	}

	conn, err := db.Connect()
	if err != nil {
		return 0, err
	}
	written := 0
	for i, class := range classes {
		// Everything may be empty: it is kept too, so that it is not
		// asked again at every aggregation.
		d := merge(batch[i].Keyword, pages[i], proper[i], class)
		if _, err := conn.ExecContext(context.Background(), `
			INSERT INTO keyword_definitions (key, category, definition, url, defined_at)
			VALUES ($1, $2, $3, $4, now())
			ON CONFLICT (key) DO UPDATE SET
				category = EXCLUDED.category,
				definition = EXCLUDED.definition,
				url = EXCLUDED.url,
				defined_at = EXCLUDED.defined_at
		`, trending.Key(names[i]), d.Category, d.Definition, d.URL); err != nil {
			return written, err
		}
		written++
	}
	return written, nil
}

// spelling returns name as the articles write it, preferably with its
// capitals: Wikipedia titles are case-sensitive ("emmanuel macron" has no
// page). A "|" would separate two titles.
func spelling(name string, articles []models.Article) string {
	best := name
	for _, a := range articles {
		for _, k := range a.Keywords {
			if trending.Key(k) == trending.Key(name) && capitals(k) > capitals(best) {
				best = k
			}
		}
	}
	return strings.ReplaceAll(strings.Join(strings.Fields(best), " "), "|", " ")
}

func capitals(s string) int {
	n := 0
	for _, r := range s {
		if unicode.IsUpper(r) {
			n++
		}
	}
	return n
}

// titleCase capitalizes each word: "jean-luc mélenchon" becomes
// "Jean-Luc Mélenchon".
func titleCase(s string) string {
	start := true
	return strings.Map(func(r rune) rune {
		if start {
			r = unicode.ToUpper(r)
		}
		start = r == ' ' || r == '-'
		return r
	}, s)
}

// lookUpBatch finds the page of each keyword. A keyword without capitals
// nor page may be a proper name written carelessly: its capitalized form
// is tried too, and proper tells that the page was found that way.
func lookUpBatch(batch []ia.KeywordToClassify) (found []page, proper []bool, err error) {
	var titles []string
	for _, k := range batch {
		titles = append(titles, k.Keyword)
		if capitals(k.Keyword) == 0 {
			titles = append(titles, titleCase(k.Keyword))
		}
	}
	pages, err := lookUp(context.Background(), titles)
	if err != nil {
		return nil, nil, err
	}
	found, proper = make([]page, len(batch)), make([]bool, len(batch))
	for i, k := range batch {
		p, ok := pages[k.Keyword]
		if !ok && capitals(k.Keyword) == 0 {
			p, proper[i] = pages[titleCase(k.Keyword)]
		}
		found[i] = p
	}
	return found, proper, nil
}

// commonNouns are the categories whose keywords are not proper names.
var commonNouns = map[string]bool{"Thème": true, "Fonction": true, "Loi": true}

// merge builds the definition of a keyword from its page and its class.
func merge(keyword string, p page, proper bool, class ia.KeywordClass) Definition {
	d := Definition{Category: class.Category}
	// Theme is the catch-all: for a category the model made up, and for
	// the common nouns ("enquête") it takes for an affair, which has a
	// name of its own.
	if d.Category == "" || d.Category == "Affaire" && capitals(keyword) == 0 {
		d.Category = "Thème"
	}
	// A page found by adding capitals is only right for a proper name.
	if class.SameSense && (!proper || !commonNouns[d.Category]) {
		d.Definition, d.URL = p.Definition, p.URL
	}
	return d
}

var months = map[string]bool{
	"janvier": true, "février": true, "mars": true, "avril": true, "mai": true, "juin": true, "juillet": true,
	"août": true, "septembre": true, "octobre": true, "novembre": true, "décembre": true,
}

// isDate reports whether every word of key is a number or a month
// ("2027", "décembre 2026"): nothing to define.
func isDate(key string) bool {
	for _, w := range strings.Fields(key) {
		if _, err := strconv.Atoi(w); err != nil && !months[w] {
			return false
		}
	}
	return true
}
