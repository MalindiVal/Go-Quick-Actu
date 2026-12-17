package controllers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/internal/keywords"
	"goquickactu/internal/trending"
	"goquickactu/socialtrends"
	"goquickactu/topics"
)

// baselineDays is the comparison period: a subject trends when it is
// talked about more than over the previous week.
const baselineDays = 7

// GetTrending returns the subjects many sources talk about in the last
// `hours` hours (default 24, 1 to 168), more than usual.
//
// GET /trending?hours=24&limit=15
func GetTrending(c *gin.Context) {
	hours, err := strconv.Atoi(c.DefaultQuery("hours", "24"))
	if err != nil || hours < 1 || hours > 168 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "hours doit être un entier entre 1 et 168"})
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "15"))
	if err != nil || limit < 1 || limit > 50 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit doit être un entier entre 1 et 50"})
		return
	}

	to := time.Now()
	trends, err := computeTrends(to, hours, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	describeTrends(trends)
	c.JSON(http.StatusOK, gin.H{
		"hours":       hours,
		"from":        to.Add(-time.Duration(hours) * time.Hour),
		"to":          to,
		"compared_to": strconv.Itoa(baselineDays) + " jours précédents",
		"trends":      trends,
	})
}

// describeTrends adds the category and definition of each trend, when
// known. An error only hides them.
func describeTrends(trends []trending.Trend) {
	names := make([]string, len(trends))
	for i, t := range trends {
		names[i] = t.Keyword
	}
	found, err := keywords.Find(names)
	if err != nil {
		log.Printf("keywords: %v", err)
	}
	for i := range trends {
		d := found[trending.Key(trends[i].Keyword)]
		trends[i].Category, trends[i].Definition, trends[i].DefinitionURL = d.Category, d.Definition, d.URL
	}
}

// computeTrends ranks the trending subjects of the hours before to.
func computeTrends(to time.Time, hours, limit int) ([]trending.Trend, error) {
	from := to.Add(-time.Duration(hours) * time.Hour)
	recent, err := articledao.GetKeywordMentions(from, to)
	if err != nil {
		return nil, err
	}
	baseline, err := articledao.CountArticlesByKeyword(from.AddDate(0, 0, -baselineDays), from)
	if err != nil {
		return nil, err
	}

	return trending.Compute(recent, baseline, trending.Options{
		MinSources:      2,
		BaselineWindows: float64(baselineDays*24) / float64(hours),
		// The news types are categories, not subjects; nor is the country
		// every source covers.
		Exclude: append([]string{"France", "actualité", "actualités"}, topics.Topics...),
		Limit:   limit,
	}), nil
}

// pressWindow is how far back press articles are matched against the
// social trends.
const pressWindow = 48 * time.Hour

// GetSocialTrending returns what trends outside the press (Google searches
// in France, Reddit when configured), each with its press coverage over
// the last 48 hours, plus the platforms that cannot be followed and why.
//
// GET /trending/social
func GetSocialTrending(c *gin.Context) {
	platforms := socialtrends.Fetch(c.Request.Context())

	to := time.Now()
	mentions, err := articledao.GetKeywordMentions(to.Add(-pressWindow), to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	socialtrends.NewPressIndex(mentions).Annotate(platforms)

	c.JSON(http.StatusOK, gin.H{
		"press_window_hours": int(pressWindow.Hours()),
		"platforms":          platforms,
	})
}
