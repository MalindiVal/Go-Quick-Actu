package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/internal/sources"
	"goquickactu/models"
)

// GetVideos lists the latest videos of the YouTube channels among the
// sources. Query: hours (1–168, default 48), limit (1–60, default 24).
func GetVideos(c *gin.Context) {
	hours := clampInt(c.Query("hours"), 48, 1, 168)
	limit := clampInt(c.Query("limit"), 24, 1, 60)

	videos, err := articledao.GetSourceArticles(sources.VideoSources(), "", time.Now().Add(-time.Duration(hours)*time.Hour), limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if videos == nil {
		videos = []models.Article{}
	}
	c.JSON(http.StatusOK, gin.H{"hours": hours, "channels": sources.VideoSources(), "videos": videos})
}

// clampInt parses a query value, falling back to def when it is missing or
// invalid, and bounds it to [min, max].
func clampInt(raw string, def, min, max int) int {
	n, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	if n < min {
		return min
	}
	if n > max {
		return max
	}
	return n
}
