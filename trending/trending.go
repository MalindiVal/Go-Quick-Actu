// Package trending finds the subjects the press is talking about right
// now, from the keywords the AI extracted from each article.
//
// A keyword trends when several distinct sources use it in the recent
// window AND it is mentioned more than usual: a subject that is always
// there ("France", "gouvernement") ranks below one that just appeared.
// No AI call is involved, so the ranking is cheap enough to compute on
// every request.
package trending

import (
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
)

// Mention is one keyword of one article published in the recent window.
type Mention struct {
	Keyword     string
	ArticleID   int
	Source      string
	SourceType  string
	PublishedAt time.Time
	Topic       string // main type of the article, "" if none
}

// Status tells how a subject evolves against the previous period.
type Status string

const (
	StatusNew    Status = "new"    // absent from the previous period
	StatusRising Status = "rising" // at least twice as present as before
	StatusSteady Status = "steady" // already present before
)

// Trend is one trending subject.
type Trend struct {
	Keyword string `json:"keyword"`
	// Related are the other keywords used for the same articles ("Lecornu"
	// for "Sébastien Lecornu"), folded into this trend.
	Related     []string       `json:"related,omitempty"`
	Score       float64        `json:"score"`
	Articles    int            `json:"articles"`
	Sources     int            `json:"sources"`
	SourceTypes map[string]int `json:"source_types"`
	// Previous is the average number of articles per window of the same
	// length over the comparison period.
	Previous float64   `json:"previous"`
	Status   Status    `json:"status"`
	Topic    string    `json:"topic,omitempty"`
	LatestAt time.Time `json:"latest_at"`
}

// Options tunes the ranking.
type Options struct {
	// MinSources is the number of distinct sources a keyword needs: one
	// outlet repeating itself is not a trend.
	MinSources int
	// BaselineWindows is how many windows the comparison period spans, to
	// turn its article count into a per-window average.
	BaselineWindows float64
	// Exclude lists keywords too generic to be a subject (compared case-
	// insensitively), such as the news types themselves.
	Exclude []string
	Limit   int
}

// mergeSimilarity is how alike (Jaccard index of their articles) two
// keywords must be to be the same subject. Comparing both ways keeps a
// broad keyword ("gouvernement") from swallowing the precise subjects
// ("Knesset") whose few articles also mention it.
const mergeSimilarity = 0.5

type group struct {
	forms    map[string]int // spelling -> uses, to display the usual one
	articles map[int]bool
	sources  map[string]string // source -> type
	topics   map[string]int
	latest   time.Time
}

// Compute ranks the trending subjects from the recent mentions and, for
// the comparison period, the number of articles per keyword (keyed by
// lower-cased keyword).
func Compute(recent []Mention, baseline map[string]int, opt Options) []Trend {
	if opt.MinSources < 1 {
		opt.MinSources = 2
	}
	if opt.BaselineWindows <= 0 {
		opt.BaselineWindows = 1
	}
	excluded := map[string]bool{}
	for _, e := range opt.Exclude {
		excluded[Key(e)] = true
	}

	groups := map[string]*group{}
	for _, m := range recent {
		k := Key(m.Keyword)
		if k == "" || excluded[k] {
			continue
		}
		g := groups[k]
		if g == nil {
			g = &group{forms: map[string]int{}, articles: map[int]bool{}, sources: map[string]string{}, topics: map[string]int{}}
			groups[k] = g
		}
		g.forms[strings.Join(strings.Fields(m.Keyword), " ")]++
		if !g.articles[m.ArticleID] {
			g.articles[m.ArticleID] = true
			if m.Topic != "" {
				g.topics[m.Topic]++
			}
		}
		g.sources[m.Source] = m.SourceType
		if m.PublishedAt.After(g.latest) {
			g.latest = m.PublishedAt
		}
	}

	type ranked struct {
		key   string
		g     *group
		trend Trend
	}
	var list []ranked
	for k, g := range groups {
		if len(g.sources) < opt.MinSources {
			continue
		}
		prev := float64(baseline[k]) / opt.BaselineWindows
		n := len(g.articles)
		// Growth against the usual level, softened so that a big subject
		// that doubles still beats a tiny one that appears.
		growth := (float64(n) + 1) / (prev + 1)
		types := map[string]int{}
		for _, t := range g.sources {
			types[t]++
		}
		score := float64(len(g.sources)) * math.Sqrt(growth) * (1 + 0.15*float64(len(types)-1))
		// A subject belongs to a type or two; a keyword scattered over every
		// type ("France", "justice") is a theme, not a subject.
		score *= 0.4 + 0.6*concentration(g.topics, n)
		// Names (people, places, organizations, laws) make better subjects
		// than common nouns, and the AI lists them first.
		if isName(k, g.forms) {
			score *= 1.3
		}

		status := StatusSteady
		switch {
		case baseline[k] == 0:
			status = StatusNew
		case growth >= 2:
			status = StatusRising
		}
		list = append(list, ranked{k, g, Trend{
			Keyword:     usualForm(g.forms),
			Score:       math.Round(score*10) / 10,
			Articles:    n,
			Sources:     len(g.sources),
			SourceTypes: types,
			Previous:    math.Round(prev*10) / 10,
			Status:      status,
			Topic:       mainTopic(g.topics),
			LatestAt:    g.latest,
		}})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].trend.Score != list[j].trend.Score {
			return list[i].trend.Score > list[j].trend.Score
		}
		return list[i].key < list[j].key
	})

	// Fold a keyword into a better-ranked one when most of its articles
	// already carry it: the same subject written differently.
	var kept []ranked
	for _, r := range list {
		merged := false
		for i := range kept {
			if jaccard(r.g.articles, kept[i].g.articles) >= mergeSimilarity {
				kept[i].trend.Related = append(kept[i].trend.Related, r.trend.Keyword)
				merged = true
				break
			}
		}
		if !merged {
			kept = append(kept, r)
		}
	}

	out := make([]Trend, 0, len(kept))
	for _, r := range kept {
		if opt.Limit > 0 && len(out) == opt.Limit {
			break
		}
		out = append(out, r.trend)
	}
	return out
}

// Key is the form keywords are compared under: lower case, single spaces.
func Key(keyword string) string {
	return strings.ToLower(strings.Join(strings.Fields(keyword), " "))
}

// jaccard is the number of articles a and b share over the number of
// articles either has.
func jaccard(a, b map[int]bool) float64 {
	n := 0
	for id := range a {
		if b[id] {
			n++
		}
	}
	union := len(a) + len(b) - n
	if union == 0 {
		return 0
	}
	return float64(n) / float64(union)
}

// concentration is the share of the n articles whose main type is the
// most common one.
func concentration(topics map[string]int, n int) float64 {
	if n == 0 {
		return 0
	}
	best := 0
	for _, c := range topics {
		best = max(best, c)
	}
	return float64(best) / float64(n)
}

// isName tells whether a keyword is mostly written capitalized, as proper
// nouns are ("Marine Le Pen", "Loi de finances" but not "budget").
func isName(_ string, forms map[string]int) bool {
	upper, total := 0, 0
	for f, c := range forms {
		total += c
		for _, r := range f {
			if unicode.IsUpper(r) {
				upper += c
			}
			break
		}
	}
	return upper*2 > total
}

func usualForm(forms map[string]int) string {
	best, bestN := "", -1
	for f, n := range forms {
		if n > bestN || (n == bestN && f < best) {
			best, bestN = f, n
		}
	}
	return best
}

func mainTopic(topics map[string]int) string {
	best, bestN := "", 0
	for t, n := range topics {
		if n > bestN || (n == bestN && t < best) {
			best, bestN = t, n
		}
	}
	return best
}
