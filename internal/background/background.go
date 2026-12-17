// Package background finds, among the summaries already written by the
// model, those that can support a new one on the same story.
package background

import (
	"context"
	"encoding/json"
	"log"
	"sort"
	"time"

	"goquickactu/db"
	"goquickactu/ia"
	"goquickactu/internal/trending"
	"goquickactu/models"
)

const (
	// maxAge is how far back earlier summaries are looked for.
	maxAge = 7 * 24 * time.Hour
	// maxPassages keeps the prompt short: the articles matter more.
	maxPassages = 4
	// subjectWeight ranks an earlier synthesis of the same keyword above
	// a story that shares only a few articles.
	subjectWeight = 5
)

type link struct {
	Link string `json:"link"`
}

// document covers the stored texts: keyword syntheses have a keyword and
// a synthesis; editions, topics and countries have stories.
type document struct {
	Keyword   string `json:"keyword"`
	Articles  []link `json:"articles_used"`
	Synthesis struct {
		Summary string `json:"summary"`
	} `json:"synthesis"`
	Stories []struct {
		Title    string `json:"title"`
		Summary  string `json:"summary"`
		Articles []link `json:"articles"`
	} `json:"stories"`
}

type passage struct {
	ia.Background
	links   []link
	keyword string
}

// For returns the earlier summaries about the same story as articles,
// most related first: those based on some of the same articles and, when
// keyword is not empty, the previous syntheses of that keyword. Context is
// optional, so a failure is logged and gives none.
func For(keyword string, articles []models.Article) []ia.Background {
	passages, err := load(time.Now().Add(-maxAge))
	if err != nil {
		log.Printf("background: %v", err)
		return nil
	}
	return pick(passages, keyword, articles)
}

func load(since time.Time) ([]passage, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}
	rows, err := conn.QueryContext(context.Background(), `
		SELECT content, generated_at FROM ai_cache WHERE generated_at >= $1
		UNION ALL
		SELECT content, generated_at FROM digests WHERE generated_at >= $1
	`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []passage
	for rows.Next() {
		var content []byte
		var at time.Time
		if err := rows.Scan(&content, &at); err != nil {
			return nil, err
		}
		var d document
		if err := json.Unmarshal(content, &d); err != nil {
			log.Printf("background: unreadable summary skipped: %v", err)
			continue
		}
		out = append(out, d.passages(at)...)
	}
	return out, rows.Err()
}

func (d document) passages(at time.Time) []passage {
	var out []passage
	if d.Synthesis.Summary != "" {
		out = append(out, passage{ia.Background{Date: at, Title: d.Keyword, Summary: d.Synthesis.Summary}, d.Articles, d.Keyword})
	}
	for _, s := range d.Stories {
		if s.Summary != "" {
			out = append(out, passage{ia.Background{Date: at, Title: s.Title, Summary: s.Summary}, s.Articles, ""})
		}
	}
	return out
}

func pick(passages []passage, keyword string, articles []models.Article) []ia.Background {
	current := make(map[string]bool, len(articles))
	for _, a := range articles {
		current[a.Link] = true
	}
	subject := trending.Key(keyword)

	type ranked struct {
		passage
		score int
	}
	var related []ranked
	for _, p := range passages {
		score := 0
		for _, l := range p.links {
			if current[l.Link] {
				score++
			}
		}
		if subject != "" && trending.Key(p.keyword) == subject {
			score += subjectWeight
		}
		if score > 0 {
			related = append(related, ranked{p, score})
		}
	}
	sort.SliceStable(related, func(i, j int) bool {
		if related[i].score != related[j].score {
			return related[i].score > related[j].score
		}
		return related[i].Date.After(related[j].Date)
	})

	// The same story is often told by several editions: keep one of each.
	var out []ia.Background
	seen := map[string]bool{}
	for _, r := range related {
		title := trending.Key(r.Title)
		if seen[title] {
			continue
		}
		seen[title] = true
		out = append(out, r.Background)
		if len(out) == maxPassages {
			break
		}
	}
	return out
}
