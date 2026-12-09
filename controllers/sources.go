package controllers

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/logos"
	"goquickactu/sources"
)

// GetSources returns the list of aggregated sources along with their
// indicative political leaning, so a client can display it as a legend.
func GetSources(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"sources": sources.FeedSources,
		"note":    "Ces orientations sont des caractérisations indicatives et simplifiées, à but de transparence, et ne constituent pas un jugement définitif.",
	})
}

// GetSourceLogo serves the logo of a source (?name=), read from its site
// and kept a week. 404 when the source is unknown or its site declares no
// usable logo, 502 or 504 when the site does not answer: the client then
// shows the source's initial.
func GetSourceLogo(c *gin.Context) {
	name := c.Query("name")
	var site string
	for _, s := range sources.FeedSources {
		if s.Name == name {
			site = s.Site
			break
		}
	}
	if site == "" {
		c.JSON(http.StatusNotFound, gin.H{"error": "source inconnue : " + name})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	logo, err := logos.Get(ctx, site)
	switch {
	case errors.Is(err, logos.ErrNotFound):
		c.Header("Cache-Control", "public, max-age=3600")
		c.JSON(http.StatusNotFound, gin.H{"error": "pas de logo pour " + name})
		return
	case errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled):
		c.JSON(http.StatusGatewayTimeout, gin.H{"error": "le site de la source ne répond pas"})
		return
	case err != nil:
		c.JSON(http.StatusBadGateway, gin.H{"error": "le site de la source ne répond pas : " + err.Error()})
		return
	}
	c.Header("Cache-Control", "public, max-age=604800")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, logo.ContentType, logo.Data)
}
