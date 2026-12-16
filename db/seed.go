package db

import (
	"database/sql"

	"github.com/lib/pq"

	"goquickactu/internal/sources"
	"goquickactu/topics"
)

// seedSources keeps the "sources" table in sync with the application's
// canonical feed list (goquickactu/sources), so the two never drift apart.
func seedSources(conn *sql.DB) error {
	for _, s := range sources.FeedSources {
		if _, err := conn.Exec(`
			INSERT INTO sources (name, url, kind, political_leaning)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (name) DO UPDATE SET
				url = EXCLUDED.url,
				kind = EXCLUDED.kind,
				political_leaning = EXCLUDED.political_leaning
		`, s.Name, s.URL, string(s.Kind), s.PoliticalLeaning); err != nil {
			return err
		}
	}
	return nil
}

// seedTopics keeps the "topics" table in sync with the application's
// canonical taxonomy (goquickactu/topics), so the two never drift apart:
// it adds the new types and removes the retired ones (their links to
// articles go with them).
func seedTopics(conn *sql.DB) error {
	for _, name := range topics.Topics {
		if _, err := conn.Exec(`
			INSERT INTO topics (name)
			VALUES ($1)
			ON CONFLICT (name) DO NOTHING
		`, name); err != nil {
			return err
		}
	}
	_, err := conn.Exec(`DELETE FROM topics WHERE NOT (name = ANY($1))`, pq.Array(topics.Topics))
	return err
}
