package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/countries"
	"goquickactu/digest"
)

// countryCount is one country of GET /countries.
type countryCount struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Articles int    `json:"articles"`
}

// GetCountries returns the countries the articles of the last hours are
// about, with their number of articles, most covered first.
//
// GET /countries?hours=168
func GetCountries(c *gin.Context) {
	hours, ok := periodHours(c)
	if !ok {
		return
	}
	if c.Query("hours") == "" {
		hours = maxTopicHours
	}

	to := time.Now().In(digest.Paris)
	from := to.Add(-time.Duration(hours) * time.Hour)
	counts, err := articledao.CountArticlesByCountry(from, to)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	list := make([]countryCount, 0, len(counts))
	for _, n := range counts {
		if name := countries.Name(n.Code); name != "" {
			list = append(list, countryCount{n.Code, name, n.Articles})
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"period_start": from,
		"period_end":   to,
		"countries":    list,
	})
}

// GetCountrySynthesis summarizes the recent news about one country, as
// GetTopicSynthesis does for a topic.
//
// GET /synthesis/country?country=US&hours=24&min_level=1
func GetCountrySynthesis(c *gin.Context) {
	code, ok := countries.Code(c.Query("country"))
	if !ok {
		c.JSON(http.StatusBadRequest, gin.H{"error": "le paramètre 'country' doit être un code de pays (FR, US, GB...)"})
		return
	}
	name := countries.Name(code)
	answerPeriod(c, func(hours int) period {
		return period{country: code, subject: "les informations concernant le pays « " + name + " »", hours: hours}
	}, gin.H{
		"country": countries.Country{Code: code, Name: name},
	})
}
