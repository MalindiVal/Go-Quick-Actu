// Package digest produces the daily news roundups: three editions at
// fixed times (8h, 12h, 20h, Paris time), stored once generated, plus a
// "direct" edition built on demand from the latest articles.
package digest

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // the runtime image has no time zone database

	"goquickactu/articledao"
	"goquickactu/db"
	"goquickactu/ia"
	"goquickactu/internal/aicache"
	"goquickactu/internal/background"
	"goquickactu/models"
)

// Edition names, as used in the API.
const (
	Morning = "8h"
	Noon    = "12h"
	Evening = "20h"
	Live    = "direct"
)

const (
	// maxArticles bounds the prompt of one roundup.
	maxArticles = 60
	// liveWindow is how far back the direct edition looks.
	liveWindow = 3 * time.Hour
)

// livePolicy: the direct edition is rewritten at most every 10 minutes,
// and never served more than an hour late.
var livePolicy = aicache.Policy{RefreshAfter: 10 * time.Minute, MaxStale: time.Hour}

// Paris is the time zone editions are scheduled in.
var Paris = mustLoad("Europe/Paris")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}

// ErrNotYet is returned for a scheduled edition whose time has not come.
var ErrNotYet = errors.New("cette édition n'est pas encore disponible")

// ErrNoArticles is returned when no article was published in the window.
var ErrNoArticles = errors.New("aucun article publié sur cette période")

// Edition is a generated roundup.
type Edition struct {
	Edition     string    `json:"edition"`
	Date        string    `json:"date"`
	PeriodStart time.Time `json:"period_start"`
	PeriodEnd   time.Time `json:"period_end"`
	GeneratedAt time.Time `json:"generated_at"`
	ArticlesIn  int       `json:"articles_count"`
	ia.Digest
}

// scheduled maps each fixed edition to its hour, and to the hour the
// previous edition was published: each edition covers what happened
// since the previous one (8h covers the night since 20h the day before).
var scheduled = map[string]struct{ hour, since int }{
	Morning: {8, -4}, // 20h the day before
	Noon:    {12, 8},
	Evening: {20, 12},
}

// IsValid tells whether name is a known edition.
func IsValid(name string) bool {
	_, ok := scheduled[name]
	return ok || name == Live
}

// Names lists the editions, for error messages.
func Names() []string { return []string{Morning, Noon, Evening, Live} }

// window returns the period a fixed edition of day covers.
func window(edition string, day time.Time) (from, to time.Time) {
	s := scheduled[edition]
	y, m, d := day.In(Paris).Date()
	to = time.Date(y, m, d, s.hour, 0, 0, 0, Paris)
	from = time.Date(y, m, d, 0, 0, 0, 0, Paris).Add(time.Duration(s.since) * time.Hour)
	return from, to
}

// Get returns a fixed edition of day: the stored one if it exists,
// otherwise it generates it, provided its time has come. That way an
// edition is available even if the scheduler missed it.
func Get(edition string, day time.Time) (Edition, error) {
	if edition == Live {
		return GetLive()
	}

	date := day.In(Paris).Format("2006-01-02")
	if stored, err := load(edition, date); err == nil {
		return stored, nil
	} else if !errors.Is(err, sql.ErrNoRows) {
		return Edition{}, err
	}

	if _, to := window(edition, day); time.Now().Before(to) {
		return Edition{}, ErrNotYet
	}
	return Generate(edition, day)
}

// Generate builds a fixed edition of day and stores it, replacing any
// previous version.
func Generate(edition string, day time.Time) (Edition, error) {
	if _, ok := scheduled[edition]; !ok {
		return Edition{}, fmt.Errorf("digest: unknown scheduled edition %q", edition)
	}
	from, to := window(edition, day)
	label := fmt.Sprintf("édition de %s du %s, du %s au %s",
		edition, frenchDate(to), from.Format("02/01 15h04"), to.Format("02/01 15h04"))

	e, err := build(edition, from, to, label)
	if err != nil {
		return Edition{}, err
	}
	return e, save(e)
}

// GetLive returns the direct edition: the last few hours. When new
// articles came in, the previous one is served while the next is written
// in the background.
func GetLive() (Edition, error) {
	to := time.Now().In(Paris)
	from := to.Add(-liveWindow)
	articles, err := articledao.GetArticlesBetween(from, to, "", "", maxArticles)
	if err != nil {
		return Edition{}, err
	}
	if len(articles) == 0 {
		return Edition{}, ErrNoArticles
	}
	return aicache.Get("digest:"+Live, aicache.Fingerprint(articles), livePolicy, func() (Edition, error) {
		return write(Live, from, to, fmt.Sprintf("en direct, les dernières %d heures", int(liveWindow.Hours())), articles)
	})
}

func build(edition string, from, to time.Time, label string) (Edition, error) {
	articles, err := articledao.GetArticlesBetween(from, to, "", "", maxArticles)
	if err != nil {
		return Edition{}, err
	}
	if len(articles) == 0 {
		return Edition{}, ErrNoArticles
	}
	return write(edition, from, to, label, articles)
}

func write(edition string, from, to time.Time, label string, articles []models.Article) (Edition, error) {
	maxStories := 8
	if edition == Live {
		maxStories = 5
	}
	d, err := ia.Summarize(articles, maxStories, label, background.For("", articles)...)
	if err != nil {
		return Edition{}, err
	}

	return Edition{
		Edition:     edition,
		Date:        to.In(Paris).Format("2006-01-02"),
		PeriodStart: from,
		PeriodEnd:   to,
		GeneratedAt: time.Now().In(Paris),
		ArticlesIn:  len(articles),
		Digest:      d,
	}, nil
}

func save(e Edition) error {
	conn, err := db.Connect()
	if err != nil {
		return err
	}
	content, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = conn.ExecContext(context.Background(), `
		INSERT INTO digests (edition, edition_date, content, generated_at)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (edition, edition_date) DO UPDATE SET
			content = EXCLUDED.content,
			generated_at = EXCLUDED.generated_at
	`, e.Edition, e.Date, content, e.GeneratedAt)
	return err
}

func load(edition, date string) (Edition, error) {
	conn, err := db.Connect()
	if err != nil {
		return Edition{}, err
	}
	var content []byte
	if err := conn.QueryRowContext(context.Background(),
		`SELECT content FROM digests WHERE edition = $1 AND edition_date = $2`,
		edition, date).Scan(&content); err != nil {
		return Edition{}, err
	}
	var e Edition
	return e, json.Unmarshal(content, &e)
}

var (
	frenchMonths = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
	frenchDays   = []string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"}
)

func frenchDate(t time.Time) string {
	t = t.In(Paris)
	return strings.Join([]string{frenchDays[t.Weekday()], fmt.Sprint(t.Day()), frenchMonths[t.Month()-1], fmt.Sprint(t.Year())}, " ")
}
