package articledao

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/lib/pq"

	"goquickactu/db"
	"goquickactu/internal/trending"
	"goquickactu/models"
	"goquickactu/topics"
)

func GetByID(ctx context.Context, id int64) (*models.Article, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(ctx, selectArticlesBase+`
        WHERE a.id = $1
    `, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles, err := scanArticles(rows)
	if err != nil {
		return nil, err
	}

	if len(articles) == 0 {
		return nil, sql.ErrNoRows
	}

	return &articles[0], nil
}

// SaveArticle inserts or updates an article.
//
// analyzed tells whether article.Keywords / article.Topics come from a
// successful AI analysis. When it is false (the analysis failed), only the
// RSS fields are written: an existing article keeps its types and keywords
// instead of having them wiped by a transient AI failure.
func SaveArticle(article models.Article, analyzed bool) error {
	conn, err := db.Connect()
	if err != nil {
		return err
	}

	ctx := context.Background()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var sourceID int
	if err := tx.QueryRowContext(ctx, `SELECT id FROM sources WHERE name = $1`, article.Source).Scan(&sourceID); err != nil {
		return err
	}

	version := 0
	if analyzed {
		version = topics.Version
	}

	var articleID int
	err = tx.QueryRowContext(ctx, `
		INSERT INTO articles (title, link, description, source_id, published_at, taxonomy_version, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($8, ''))
		ON CONFLICT (link) DO UPDATE SET
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			source_id = EXCLUDED.source_id,
			published_at = EXCLUDED.published_at,
			taxonomy_version = CASE WHEN $7::boolean THEN EXCLUDED.taxonomy_version ELSE articles.taxonomy_version END,
			image_url = COALESCE(EXCLUDED.image_url, articles.image_url)
		RETURNING id
	`, article.Title, article.Link, article.Description, sourceID, article.PublishedAt, version, analyzed, article.Image).Scan(&articleID)
	if err != nil {
		return err
	}

	if !analyzed {
		return tx.Commit()
	}

	// Types: replace the previous ones, keeping the model's order (the
	// first is the main type). Unknown names are skipped.
	if _, err := tx.ExecContext(ctx, `DELETE FROM article_topics WHERE article_id = $1`, articleID); err != nil {
		return err
	}
	for i, name := range article.Topics {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO article_topics (article_id, topic_id, position)
			SELECT $1, id, $3 FROM topics WHERE name = $2
			ON CONFLICT (article_id, topic_id) DO NOTHING
		`, articleID, name, i); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM article_countries WHERE article_id = $1`, articleID); err != nil {
		return err
	}
	for i, code := range article.Countries {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO article_countries (article_id, country, position)
			VALUES ($1, $2, $3)
			ON CONFLICT (article_id, country) DO NOTHING
		`, articleID, code, i); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, `DELETE FROM article_keywords WHERE article_id = $1`, articleID); err != nil {
		return err
	}

	for _, keyword := range article.Keywords {
		var keywordID int
		err = tx.QueryRowContext(ctx, `
			INSERT INTO keywords (name)
			VALUES ($1)
			ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name
			RETURNING id
		`, keyword).Scan(&keywordID)
		if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO article_keywords (article_id, keyword_id)
			VALUES ($1, $2)
			ON CONFLICT (article_id, keyword_id) DO NOTHING
		`, articleID, keywordID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// GetAnalyzedLinks returns the links of the articles that a previous
// aggregation analyzed successfully under the current taxonomy
// (topics.Version), so the aggregation can skip them instead of paying
// for a new AI call. Articles analyzed under an older taxonomy are left
// out, so they get analyzed again with the current types.
func GetAnalyzedLinks() (map[string]bool, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), `
		SELECT DISTINCT a.link
		FROM articles a
		JOIN article_keywords ak ON ak.article_id = a.id
		WHERE a.taxonomy_version = $1
	`, topics.Version)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	links := make(map[string]bool)
	for rows.Next() {
		var link string
		if err := rows.Scan(&link); err != nil {
			return nil, err
		}
		links[link] = true
	}

	return links, rows.Err()
}

const selectArticlesBase = `
	SELECT
		a.title,
		a.link,
		a.description,
		s.name AS source,
		s.kind,
		s.political_leaning,
		a.published_at,
		COALESCE((
			SELECT array_agg(t.name ORDER BY at.position, t.name)
			FROM article_topics at
			JOIN topics t ON t.id = at.topic_id
			WHERE at.article_id = a.id
		), '{}') AS topics,
		COALESCE((
			SELECT array_agg(k.name ORDER BY k.name)
			FROM article_keywords ak
			JOIN keywords k ON k.id = ak.keyword_id
			WHERE ak.article_id = a.id
		), '{}') AS keywords,
		COALESCE((
			SELECT array_agg(ac.country::text ORDER BY ac.position)
			FROM article_countries ac
			WHERE ac.article_id = a.id
		), '{}') AS countries,
		COALESCE(a.image_url, '') AS image,
		(
			SELECT json_build_object('kind', aw.kind, 'title', aw.title, 'year', aw.year,
				'ratings', COALESCE(wr.ratings, '[]'::jsonb))::text
			FROM article_works aw
			LEFT JOIN work_ratings wr ON wr.kind = aw.kind AND wr.title_key = aw.title_key AND wr.year = aw.year
			WHERE aw.article_id = a.id AND aw.kind <> ''
		) AS work
	FROM articles a
	JOIN sources s ON s.id = a.source_id
`

func GetAllArticles() ([]models.Article, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), selectArticlesBase+`
		ORDER BY a.published_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanArticles(rows)
}

// likeEscaper neutralizes LIKE wildcards in user input, so a keyword such
// as "100%" is searched literally.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// GetArticlesByKeyword returns, most recent first, up to limit articles
// that have at least one keyword containing keyword (case-insensitive),
// across all their sources - typically used to gather the various
// articles covering the same news story before synthesizing them.
//
// Matching on "contains" rather than equality matters because the model
// writes the same idea in several forms: "présidentiel" must also find
// "Présidentielle 2027" or "campagne présidentielle".
func GetArticlesByKeyword(keyword string, limit int) ([]models.Article, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), selectArticlesBase+`
		WHERE a.id IN (
			SELECT ak2.article_id
			FROM article_keywords ak2
			JOIN keywords k2 ON k2.id = ak2.keyword_id
			WHERE k2.name ILIKE '%' || $1 || '%'
		)
		ORDER BY a.published_at DESC
		LIMIT $2
	`, likeEscaper.Replace(strings.TrimSpace(keyword)), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanArticles(rows)
}

func scanArticles(rows *sql.Rows) ([]models.Article, error) {
	var articles []models.Article
	for rows.Next() {
		var article models.Article
		var work sql.NullString
		if err := rows.Scan(
			&article.Title,
			&article.Link,
			&article.Description,
			&article.Source,
			&article.SourceType,
			&article.PoliticalLeaning,
			&article.PublishedAt,
			pq.Array(&article.Topics),
			pq.Array(&article.Keywords),
			pq.Array(&article.Countries),
			&article.Image,
			&work,
		); err != nil {
			return nil, err
		}
		if work.Valid {
			var w models.Work
			if err := json.Unmarshal([]byte(work.String), &w); err == nil {
				article.Work = &w
			}
		}
		articles = append(articles, article)
	}

	return articles, rows.Err()
}

// GetArticlesBetween returns up to limit articles published in [from, to),
// optionally restricted to articles having one type (topic == "" means
// every type) and about one country (an ISO 3166-1 code, "" for any).
//
// When there are more than limit, they are picked in turn from each
// source, most recent first, so that prolific feeds do not crowd out the
// others and a roundup still reflects every kind of source.
func GetArticlesBetween(from, to time.Time, topic, country string, limit int) ([]models.Article, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), selectArticlesBase+`
		WHERE a.published_at >= $1 AND a.published_at < $2
		  AND ($3 = '' OR EXISTS (
			SELECT 1
			FROM article_topics at
			JOIN topics t ON t.id = at.topic_id
			WHERE at.article_id = a.id AND t.name = $3
		  ))
		  AND ($4 = '' OR EXISTS (
			SELECT 1 FROM article_countries ac
			WHERE ac.article_id = a.id AND ac.country = $4
		  ))
		ORDER BY a.published_at DESC
		LIMIT 1000
	`, from, to, topic, country)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	all, err := scanArticles(rows)
	if err != nil {
		return nil, err
	}
	return balanceBySource(all, limit), nil
}

// balanceBySource keeps at most limit articles, taking them in turn from
// each source (round-robin). articles must be sorted most recent first;
// the result is too.
func balanceBySource(articles []models.Article, limit int) []models.Article {
	if len(articles) <= limit {
		return articles
	}

	bySource := map[string][]models.Article{}
	var order []string
	for _, a := range articles {
		if _, ok := bySource[a.Source]; !ok {
			order = append(order, a.Source)
		}
		bySource[a.Source] = append(bySource[a.Source], a)
	}

	picked := make([]models.Article, 0, limit)
	for round := 0; len(picked) < limit; round++ {
		added := false
		for _, src := range order {
			if round < len(bySource[src]) && len(picked) < limit {
				picked = append(picked, bySource[src][round])
				added = true
			}
		}
		if !added {
			break
		}
	}

	sort.SliceStable(picked, func(i, j int) bool { return picked[i].PublishedAt.After(picked[j].PublishedAt) })
	return picked
}

// GetKeywordMentions returns every keyword of the articles published in
// [from, to), with the article's source and main type, for the trending
// subjects.
func GetKeywordMentions(from, to time.Time) ([]trending.Mention, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), `
		SELECT k.name, a.id, s.name, s.kind, a.published_at,
			COALESCE((
				SELECT t.name FROM article_topics at
				JOIN topics t ON t.id = at.topic_id
				WHERE at.article_id = a.id
				ORDER BY at.position, t.name LIMIT 1
			), '')
		FROM article_keywords ak
		JOIN keywords k ON k.id = ak.keyword_id
		JOIN articles a ON a.id = ak.article_id
		JOIN sources s ON s.id = a.source_id
		WHERE a.published_at >= $1 AND a.published_at < $2
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []trending.Mention
	for rows.Next() {
		var m trending.Mention
		if err := rows.Scan(&m.Keyword, &m.ArticleID, &m.Source, &m.SourceType, &m.PublishedAt, &m.Topic); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// CountArticlesByKeyword returns, per keyword (lower case, single spaces,
// as trending.Key), the number of articles published in [from, to).
func CountArticlesByKeyword(from, to time.Time) (map[string]int, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), `
		SELECT lower(regexp_replace(btrim(k.name), '\s+', ' ', 'g')), count(DISTINCT a.id)
		FROM article_keywords ak
		JOIN keywords k ON k.id = ak.keyword_id
		JOIN articles a ON a.id = ak.article_id
		WHERE a.published_at >= $1 AND a.published_at < $2
		GROUP BY 1
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]int{}
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, rows.Err()
}

// CountryCount is how many articles are about one country.
type CountryCount struct {
	Code     string
	Articles int
}

// CountArticlesByCountry returns, for each country, the number of
// articles about it published in [from, to), most covered first.
func CountArticlesByCountry(from, to time.Time) ([]CountryCount, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), `
		SELECT ac.country, count(*)
		FROM article_countries ac
		JOIN articles a ON a.id = ac.article_id
		WHERE a.published_at >= $1 AND a.published_at < $2
		GROUP BY ac.country
		ORDER BY count(*) DESC, ac.country
	`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []CountryCount
	for rows.Next() {
		var c CountryCount
		if err := rows.Scan(&c.Code, &c.Articles); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// GetImagelessLinks returns the links of the articles that have no image
// yet, so an aggregation can add one to articles it does not reanalyze.
func GetImagelessLinks() (map[string]bool, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}
	rows, err := conn.QueryContext(context.Background(), `SELECT link FROM articles WHERE image_url IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	links := map[string]bool{}
	for rows.Next() {
		var link string
		if err := rows.Scan(&link); err != nil {
			return nil, err
		}
		links[link] = true
	}
	return links, rows.Err()
}

// SetArticleImage sets the image of an article that has none.
func SetArticleImage(link, image string) error {
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(context.Background(),
		`UPDATE articles SET image_url = $2 WHERE link = $1 AND image_url IS NULL`, link, image)
	return err
}

// GetSourceArticles returns the latest articles of the given sources
// (the YouTube channels, the fact-checkers...) published since since,
// most recent first. A non-empty keyword keeps the articles with a
// keyword containing it, as GetArticlesByKeyword does.
func GetSourceArticles(sourceNames []string, keyword string, since time.Time, limit int) ([]models.Article, error) {
	conn, err := db.Connect()
	if err != nil {
		return nil, err
	}

	rows, err := conn.QueryContext(context.Background(), selectArticlesBase+`
		WHERE s.name = ANY($1) AND a.published_at >= $2
		  AND ($3 = '' OR a.id IN (
			SELECT ak2.article_id
			FROM article_keywords ak2
			JOIN keywords k2 ON k2.id = ak2.keyword_id
			WHERE k2.name ILIKE '%' || $3 || '%'
		  ))
		ORDER BY a.published_at DESC
		LIMIT $4
	`, pq.Array(sourceNames), since, likeEscaper.Replace(strings.TrimSpace(keyword)), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanArticles(rows)
}
