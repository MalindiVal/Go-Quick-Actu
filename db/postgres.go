package db

import (
	"database/sql"
	"fmt"
	"os"
	"sync"

	"github.com/lib/pq"

	"goquickactu/internal/sources"
	"goquickactu/topics"
)

var (
	pool     *sql.DB
	poolOnce sync.Once
	poolErr  error
)

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func dsn() string {
	if url := os.Getenv("DATABASE_URL"); url != "" {
		return url
	}

	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "root")
	name := getEnv("DB_NAME", "quickactu")
	sslmode := getEnv("DB_SSLMODE", "disable")

	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, name, sslmode)
}

// Connect returns a shared, lazily-initialized PostgreSQL connection pool,
// creating the schema on first use.
func Connect() (*sql.DB, error) {
	poolOnce.Do(func() {
		conn, err := sql.Open("postgres", dsn())
		if err != nil {
			poolErr = err
			return
		}

		if err := conn.Ping(); err != nil {
			poolErr = err
			return
		}

		if err := initSchema(conn); err != nil {
			poolErr = err
			return
		}

		if err := seedSources(conn); err != nil {
			poolErr = err
			return
		}

		if err := seedTopics(conn); err != nil {
			poolErr = err
			return
		}

		pool = conn
	})

	return pool, poolErr
}

func initSchema(conn *sql.DB) error {
	statements := []string{
		`CREATE TABLE IF NOT EXISTS sources (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL UNIQUE,
			url TEXT NOT NULL UNIQUE,
			political_leaning TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS keywords (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS topics (
			id SERIAL PRIMARY KEY,
			name TEXT NOT NULL UNIQUE
		)`,
		`CREATE TABLE IF NOT EXISTS articles (
			id SERIAL PRIMARY KEY,
			title TEXT NOT NULL,
			link TEXT NOT NULL UNIQUE,
			description TEXT,
			source_id INTEGER REFERENCES sources(id),
			topic_id INTEGER REFERENCES topics(id),
			published_at TIMESTAMPTZ
		)`,
		`CREATE TABLE IF NOT EXISTS article_keywords (
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			keyword_id INTEGER NOT NULL REFERENCES keywords(id) ON DELETE CASCADE,
			PRIMARY KEY (article_id, keyword_id)
		)`,
		// Added after the first release: existing databases get the column,
		// and their sources are all news outlets, hence the default.
		`ALTER TABLE sources ADD COLUMN IF NOT EXISTS kind TEXT NOT NULL DEFAULT 'media'`,
		`CREATE TABLE IF NOT EXISTS digests (
			edition TEXT NOT NULL,
			edition_date DATE NOT NULL,
			content JSONB NOT NULL,
			generated_at TIMESTAMPTZ NOT NULL,
			PRIMARY KEY (edition, edition_date)
		)`,
		// Illustration of the article, from its feed or its page.
		`ALTER TABLE articles ADD COLUMN IF NOT EXISTS image_url TEXT`,
		// Film, series or game an article is about (kind '' when it is about
		// none: the row records that the article was checked), and the
		// scores of each work, shared by all the articles about it.
		`CREATE TABLE IF NOT EXISTS article_works (
			article_id INTEGER PRIMARY KEY REFERENCES articles(id) ON DELETE CASCADE,
			kind TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			original_title TEXT NOT NULL DEFAULT '',
			title_key TEXT NOT NULL DEFAULT '',
			year INTEGER NOT NULL DEFAULT 0,
			checked_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`,
		`CREATE TABLE IF NOT EXISTS work_ratings (
			kind TEXT NOT NULL,
			title_key TEXT NOT NULL,
			year INTEGER NOT NULL DEFAULT 0,
			ratings JSONB NOT NULL DEFAULT '[]',
			fetched_at TIMESTAMPTZ NOT NULL,
			PRIMARY KEY (kind, title_key, year)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_articles_published_at ON articles (published_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_articles_source_id ON articles (source_id)`,
		`CREATE INDEX IF NOT EXISTS idx_articles_topic_id ON articles (topic_id)`,

		// Several types per article (taxonomy v2). position 0 is the main
		// type. articles.topic_id is kept for old databases but no longer
		// used: its values move here, then it is cleared, so running this
		// again at every start is a no-op.
		`CREATE TABLE IF NOT EXISTS article_topics (
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			topic_id INTEGER NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
			position SMALLINT NOT NULL DEFAULT 0,
			PRIMARY KEY (article_id, topic_id)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_article_topics_topic_id ON article_topics (topic_id)`,
		`INSERT INTO article_topics (article_id, topic_id, position)
			SELECT id, topic_id, 0 FROM articles WHERE topic_id IS NOT NULL
			ON CONFLICT DO NOTHING`,
		`UPDATE articles SET topic_id = NULL WHERE topic_id IS NOT NULL`,
		// Taxonomy version an article was analyzed under (see
		// topics.Version); 0 means "before versioning".
		`ALTER TABLE articles ADD COLUMN IF NOT EXISTS taxonomy_version INTEGER NOT NULL DEFAULT 0`,
		// Countries an article is about (ISO 3166-1 codes, see package
		// countries); position 0 is the main one. Articles analyzed before
		// countries were have none.
		`CREATE TABLE IF NOT EXISTS article_countries (
			article_id INTEGER NOT NULL REFERENCES articles(id) ON DELETE CASCADE,
			country CHAR(2) NOT NULL,
			position SMALLINT NOT NULL DEFAULT 0,
			PRIMARY KEY (article_id, country)
		)`,
		`CREATE INDEX IF NOT EXISTS idx_article_countries_country ON article_countries (country)`,
	}

	for _, stmt := range statements {
		if _, err := conn.Exec(stmt); err != nil {
			return err
		}
	}

	return nil
}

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
