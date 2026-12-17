package controllers

import (
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/factcheck"
	"goquickactu/internal/sources"
	"goquickactu/models"
)

// factCheckKeywordDays is how far back the articles of the fact-checkers
// are searched for a subject: a debunked rumor often comes back.
const factCheckKeywordDays = 30

// GetFactChecks returns the fact-checks: the articles of the
// fact-checking sources and, when FACTCHECK_API_KEY is set, the verdicts
// of Google's Fact Check Tools API.
//
// Query: keyword (optional subject), hours (1–720, default 168, without
// keyword), limit (1–60, default 20).
func GetFactChecks(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	hours := clampInt(c.Query("hours"), 168, 1, 720)
	limit := clampInt(c.Query("limit"), 20, 1, 60)
	if keyword != "" {
		hours = factCheckKeywordDays * 24
	}

	articles, err := articledao.GetSourceArticles(sources.FactCheckSources(), keyword, time.Now().Add(-time.Duration(hours)*time.Hour), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if articles == nil {
		articles = []models.Article{}
	}

	// Les verdicts Google ne portent que sur un sujet : sans mot-clé, rien.
	reviews := []factcheck.Review{}
	reviewsError := ""
	if keyword != "" && factcheck.Enabled() {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
		defer cancel()
		found, err := factcheck.Search(ctx, keyword)
		if err != nil {
			log.Printf("factcheck %q: %v", keyword, err)
			reviewsError = "Les vérifications de Google Fact Check sont indisponibles pour le moment."
		} else if found != nil {
			if len(found) > limit {
				found = found[:limit]
			}
			reviews = found
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"keyword":         keyword,
		"hours":           hours,
		"sources":         sources.FactCheckSources(),
		"articles":        articles,
		"reviews":         reviews,
		"reviews_enabled": factcheck.Enabled(),
		"reviews_error":   reviewsError,
	})
}
