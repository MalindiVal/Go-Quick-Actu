package controllers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/digest"
	"goquickactu/ia"
	"goquickactu/internal/aicache"
	"goquickactu/internal/background"
	"goquickactu/models"
	"goquickactu/topics"
)

// parseEditionRequest reads the edition and date query parameters shared
// by GET and POST /digest. date defaults to today (Paris time).
func parseEditionRequest(c *gin.Context) (edition string, day time.Time, ok bool) {
	edition = strings.ToLower(strings.TrimSpace(c.Query("edition")))
	if !digest.IsValid(edition) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":    "le paramètre 'edition' est requis",
			"editions": digest.Names(),
		})
		return "", time.Time{}, false
	}

	day = time.Now().In(digest.Paris)
	if raw := c.Query("date"); raw != "" {
		parsed, err := time.ParseInLocation("2006-01-02", raw, digest.Paris)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'date' doit être au format AAAA-MM-JJ"})
			return "", time.Time{}, false
		}
		day = parsed
	}
	return edition, day, true
}

// minLevel reads the optional min_level parameter (1-5): only stories at
// least that important are returned. 1 (the default) keeps them all.
func minLevel(c *gin.Context) (int, bool) {
	raw := c.Query("min_level")
	if raw == "" {
		return 1, true
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > 5 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'min_level' doit être un entier de 1 à 5"})
		return 0, false
	}
	return n, true
}

// filterStories keeps the stories whose importance level is at least
// level, in their order (most important first).
func filterStories(stories []ia.DigestStory, level int) []ia.DigestStory {
	kept := make([]ia.DigestStory, 0, len(stories))
	for _, s := range stories {
		if s.Importance.Level >= level {
			kept = append(kept, s)
		}
	}
	return kept
}

func digestError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, digest.ErrNotYet), errors.Is(err, digest.ErrNoArticles):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	default:
		log.Printf("digest failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
	}
}

// GetDigest returns a news roundup.
//
// GET /digest?edition=8h|12h|20h|direct&date=AAAA-MM-JJ&min_level=1
//
// 8h, 12h and 20h cover the period since the previous edition; they are
// generated once (by the scheduler, or on the first request after their
// time) and then served from the database. direct covers the last hours
// and is regenerated at most every few minutes.
func GetDigest(c *gin.Context) {
	edition, day, ok := parseEditionRequest(c)
	if !ok {
		return
	}
	level, ok := minLevel(c)
	if !ok {
		return
	}

	e, err := digest.Get(edition, day)
	if err != nil {
		digestError(c, err)
		return
	}
	e.Stories = filterStories(e.Stories, level)
	c.JSON(http.StatusOK, e)
}

// GenerateDigest (re)generates a scheduled edition and stores it. Called
// by the scheduler (n8n) at 8h, 12h and 20h.
//
// POST /digest?edition=8h|12h|20h&date=AAAA-MM-JJ (protected by RequireAPIKey)
func GenerateDigest(c *gin.Context) {
	edition, day, ok := parseEditionRequest(c)
	if !ok {
		return
	}
	if edition == digest.Live {
		c.JSON(http.StatusBadRequest, gin.H{"error": "l'édition 'direct' n'est pas stockée : utiliser GET /digest?edition=direct"})
		return
	}

	e, err := digest.Generate(edition, day)
	if err != nil {
		digestError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

const (
	defaultTopicHours = 24
	maxTopicHours     = 7 * 24
	topicMaxArticles  = 40
	topicMaxStories   = 6
)

// GetTopicSynthesis summarizes the recent news of one topic: its main
// stories, each with the sources that covered it.
//
// GET /synthesis/topic?topic=Politique&hours=24&min_level=1
func GetTopicSynthesis(c *gin.Context) {
	topic, ok := topics.Find(c.Query("topic"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "le paramètre 'topic' doit être un des sujets disponibles",
			"topics": topics.Topics,
		})
		return
	}
	answerPeriod(c, func(hours int) period { return topicPeriod(topic, hours) }, gin.H{"topic": topic})
}

// period is a synthesis of the last hours of the articles of one topic or
// one country; subject names them for the model.
type period struct {
	topic, country, subject string
	hours                   int
}

func topicPeriod(topic string, hours int) period {
	return period{topic: topic, subject: "le sujet « " + topic + " »", hours: hours}
}

// periodSummary is what the model wrote about a period.
type periodSummary struct {
	From          time.Time `json:"period_start"`
	To            time.Time `json:"period_end"`
	ArticlesCount int       `json:"articles_count"`
	ia.Digest
}

func (p period) key() string {
	return "period:" + p.topic + ":" + p.country + ":" + strconv.Itoa(p.hours)
}

func (p period) articles() (articles []models.Article, from, to time.Time, err error) {
	to = time.Now().In(digest.Paris)
	from = to.Add(-time.Duration(p.hours) * time.Hour)
	articles, err = articledao.GetArticlesBetween(from, to, p.topic, p.country, topicMaxArticles)
	return articles, from, to, err
}

func (p period) summarize(articles []models.Article, from, to time.Time) (periodSummary, error) {
	d, err := ia.Summarize(articles, topicMaxStories,
		p.subject+" sur les dernières "+strconv.Itoa(p.hours)+" heures",
		background.For("", articles)...)
	if err != nil {
		return periodSummary{}, err
	}
	return periodSummary{From: from, To: to, ArticlesCount: len(articles), Digest: d}, nil
}

// warm writes the synthesis ahead of a visit.
func (p period) warm() error {
	articles, from, to, err := p.articles()
	if err != nil || len(articles) == 0 {
		return err
	}
	return aicache.Warm(p.key(), aicache.Fingerprint(articles),
		func() (periodSummary, error) { return p.summarize(articles, from, to) })
}

// answerPeriod answers the synthesis of the period newPeriod builds from
// the "hours" query parameter; fields are added to the answer.
func answerPeriod(c *gin.Context, newPeriod func(hours int) period, fields gin.H) {
	level, ok := minLevel(c)
	if !ok {
		return
	}
	hours, ok := periodHours(c)
	if !ok {
		return
	}

	p := newPeriod(hours)
	articles, from, to, err := p.articles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(articles) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "aucun article sur ce sujet pendant cette période"})
		return
	}

	s, err := aicache.Get(p.key(), aicache.Fingerprint(articles), synthesisPolicy,
		func() (periodSummary, error) { return p.summarize(articles, from, to) })
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := gin.H{
		"period_start":   s.From,
		"period_end":     s.To,
		"articles_count": s.ArticlesCount,
		"overview":       s.Overview,
		"stories":        filterStories(s.Stories, level),
	}
	for k, v := range fields {
		response[k] = v
	}
	c.JSON(http.StatusOK, response)
}

// periodHours reads the "hours" query parameter: defaultTopicHours when
// absent, at most maxTopicHours. It answers 400 itself when invalid.
func periodHours(c *gin.Context) (int, bool) {
	raw := c.Query("hours")
	if raw == "" {
		return defaultTopicHours, true
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'hours' doit être un entier positif"})
		return 0, false
	}
	return min(parsed, maxTopicHours), true
}
