package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"goquickactu/parlement"
)

const (
	defaultVotesLimit = 30
	maxVotesLimit     = 200
)

// GetVotes returns the bills voted on by the Assemblée nationale and the
// Sénat, with how each political group voted, most recently voted first.
// With q, only the bills whose title has every word of q.
//
// GET /votes?q=retraites&limit=30
func GetVotes(c *gin.Context) {
	limit := defaultVotesLimit
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'limit' doit être un entier positif"})
			return
		}
		limit = min(n, maxVotesLimit)
	}

	all, updated := parlement.Laws()
	if updated.IsZero() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "les votes sont en cours de chargement, réessayez dans une minute"})
		return
	}

	laws := all
	if q := c.Query("q"); q != "" {
		laws = parlement.Search(q, limit)
	} else if len(laws) > limit {
		laws = laws[:limit]
	}
	if laws == nil {
		laws = []parlement.Law{}
	}

	c.JSON(http.StatusOK, gin.H{
		"laws":       laws,
		"total":      len(all),
		"updated_at": updated,
		"note":       "Votes sur l'ensemble des projets et propositions de loi, depuis le début de la session précédente. Sources : open data de l'Assemblée nationale et scrutins publics du Sénat.",
	})
}
