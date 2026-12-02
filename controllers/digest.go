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
	level, ok := minLevel(c)
	if !ok {
		return
	}

	topic, ok := topics.Find(c.Query("topic"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "le paramètre 'topic' doit être un des sujets disponibles",
			"topics": topics.Topics,
		})
		return
	}

	hours := defaultTopicHours
	if raw := c.Query("hours"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'hours' doit être un entier positif"})
			return
		}
		hours = min(parsed, maxTopicHours)
	}

	to := time.Now().In(digest.Paris)
	from := to.Add(-time.Duration(hours) * time.Hour)
	articles, err := articledao.GetArticlesBetween(from, to, topic, topicMaxArticles)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if len(articles) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "aucun article sur ce sujet pendant cette période"})
		return
	}

	d, err := ia.Summarize(articles, topicMaxStories,
		"le sujet « "+topic+" » sur les dernières "+strconv.Itoa(hours)+" heures")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"topic":          topic,
		"period_start":   from,
		"period_end":     to,
		"articles_count": len(articles),
		"overview":       d.Overview,
		"stories":        filterStories(d.Stories, level),
	})
}
