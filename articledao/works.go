package articledao

import (
	"context"
	"encoding/json"
	"time"

	"github.com/lib/pq"

	"goquickactu/db"
	"goquickactu/ratings"
)

// CultureArticle is an article whose work (film, series, game) is still
// to be looked for.
type CultureArticle struct {
	Link, Title, Description string
}

// cultureTopics are the types whose articles may be about a rated work.
var cultureTopics = []string{"Cinéma", "Télévision", "Gaming"}

// GetUncheckedCultureArticles returns up to limit articles published since
// `since`, of a culture type, whose work was never looked for, newest
// first.
func GetUncheckedCultureArticles(since time.Time, limit int) ([]CultureArticle, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}
	rows, err := conn.QueryContext(context.Background(), `
		SELECT a.link, a.title, COALESCE(a.description, '')
		FROM articles a
		WHERE a.published_at >= $1
		  AND NOT EXISTS (SELECT 1 FROM article_works aw WHERE aw.article_id = a.id)
		  AND EXISTS (
			SELECT 1 FROM article_topics at JOIN topics t ON t.id = at.topic_id
			WHERE at.article_id = a.id AND t.name = ANY($2)
		  )
		ORDER BY a.published_at DESC
		LIMIT $3
	`, since, pq.Array(cultureTopics), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CultureArticle
	for rows.Next() {
		var a CultureArticle
		if err := rows.Scan(&a.Link, &a.Title, &a.Description); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// SaveArticleWork records the work of an article; kind "" records that
// the article is about none.
func SaveArticleWork(link, kind, title, originalTitle string, year int) error {
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(context.Background(), `
		INSERT INTO article_works (article_id, kind, title, original_title, title_key, year, checked_at)
		SELECT id, $2, $3, $4, $5, $6, now() FROM articles WHERE link = $1
		ON CONFLICT (article_id) DO UPDATE SET
			kind = EXCLUDED.kind, title = EXCLUDED.title, original_title = EXCLUDED.original_title,
			title_key = EXCLUDED.title_key, year = EXCLUDED.year, checked_at = EXCLUDED.checked_at
	`, link, kind, title, originalTitle, ratings.Fold(title), year)
	return err
}

// RatingsFetchedAt returns when the scores of a work were last fetched,
// zero if never.
func RatingsFetchedAt(kind, title string, year int) (time.Time, error) {
	conn, err := db.Connect()
	if err != nil {
		return time.Time{}, err
	}
	var at time.Time
	err = conn.QueryRowContext(context.Background(),
		`SELECT fetched_at FROM work_ratings WHERE kind = $1 AND title_key = $2 AND year = $3`,
		kind, ratings.Fold(title), year).Scan(&at)
	if err != nil {
		return time.Time{}, nil // never fetched
	}
	return at, nil
}

// SaveRatings stores the scores of a work (possibly none, so that a work
// without scores is not looked up again at every run).
func SaveRatings(kind, title string, year int, rs []ratings.Rating) error {
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	if rs == nil {
		rs = []ratings.Rating{}
	}
	data, err := json.Marshal(rs)
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(context.Background(), `
		INSERT INTO work_ratings (kind, title_key, year, ratings, fetched_at)
		VALUES ($1, $2, $3, $4, now())
		ON CONFLICT (kind, title_key, year) DO UPDATE SET ratings = EXCLUDED.ratings, fetched_at = EXCLUDED.fetched_at
	`, kind, ratings.Fold(title), year, string(data))
	return err
}

// StaleWork is a work whose scores are due for a refresh.
type StaleWork struct {
	Kind, Title, OriginalTitle string
	Year                       int
}

// GetStaleWorks returns up to limit works of articles published since
// `since` whose scores were fetched before `before`: the scores of a
// recent release still move.
func GetStaleWorks(since, before time.Time, limit int) ([]StaleWork, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}
	rows, err := conn.QueryContext(context.Background(), `
		SELECT DISTINCT ON (aw.kind, aw.title_key, aw.year) aw.kind, aw.title, aw.original_title, aw.year
		FROM article_works aw
		JOIN articles a ON a.id = aw.article_id
		JOIN work_ratings wr ON wr.kind = aw.kind AND wr.title_key = aw.title_key AND wr.year = aw.year
		WHERE aw.kind <> '' AND a.published_at >= $1 AND wr.fetched_at < $2
		LIMIT $3
	`, since, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StaleWork
	for rows.Next() {
		var w StaleWork
		if err := rows.Scan(&w.Kind, &w.Title, &w.OriginalTitle, &w.Year); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
