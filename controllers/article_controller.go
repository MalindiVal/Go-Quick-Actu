package controllers

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"

	"goquickactu/articledao"
	"goquickactu/ia"
	"goquickactu/models"
	"goquickactu/rss"
	"goquickactu/sources"
)

// aggregating is true while an aggregation runs in the background, so a
// second POST /aggregate cannot start a concurrent (and costly) run.
var aggregating atomic.Bool

// AggregateArticles starts an aggregation in the background and returns
// 202 Accepted right away: fetching every feed and analyzing each new
// article with the AI takes far longer than an HTTP request should.
// Progress and errors are written to the server logs.
//
// POST /aggregate (protected by RequireAPIKey)
func AggregateArticles(c *gin.Context) {
	if !aggregating.CompareAndSwap(false, true) {
		c.JSON(http.StatusConflict, gin.H{"error": "une agrégation est déjà en cours"})
		return
	}

	go func() {
		defer aggregating.Store(false)
		runAggregation()
	}()

	c.JSON(http.StatusAccepted, gin.H{"message": "agrégation lancée en arrière-plan"})
}

// defaultMaxItemsPerFeed bounds how many items are taken from each feed per
// run (the most recent ones, feeds being newest first). Some feeds, like
// INSEE's, list hundreds of entries, and each new one costs a model call.
const defaultMaxItemsPerFeed = 20

// maxBackfillPageFetches bounds, per run, the article pages downloaded to
// find the image of articles analyzed before images were collected.
const maxBackfillPageFetches = 300

func maxItemsPerFeed() int {
	if n, err := strconv.Atoi(os.Getenv("MAX_ITEMS_PER_FEED")); err == nil && n > 0 {
		return n
	}
	return defaultMaxItemsPerFeed
}

// runAggregation fetches every feed and saves its articles. Articles that
// a previous run already analyzed are skipped, so the AI is only called
// for new (or previously failed) articles.
func runAggregation() {
	start := time.Now()

	analyzed, err := articledao.GetAnalyzedLinks()
	if err != nil {
		log.Printf("aggregation aborted: failed to load analyzed articles: %v", err)
		return
	}

	imageless, err := articledao.GetImagelessLinks()
	if err != nil {
		log.Printf("aggregation: failed to load articles without image: %v", err)
		imageless = map[string]bool{}
	}

	var saved, skipped, analysisErrors, errorsCount, imagesAdded, pageFetches int
	maxItems := maxItemsPerFeed()

	for _, source := range sources.FeedSources {
		items, err := rss.FetchFeed(source.URL)
		if err != nil {
			log.Printf("failed to fetch feed %s: %v", source.URL, err)
			errorsCount++
			continue
		}
		log.Printf("Fetched %d items from %s (%s)", len(items), source.Name, source.Kind)
		if len(items) > maxItems {
			items = items[:maxItems]
		}

		for _, item := range items {
			if item.Link == "" {
				skipped++
				continue
			}
			if analyzed[item.Link] {
				// Already analyzed: only give it the image it lacks, without
				// calling the AI again.
				if imageless[item.Link] {
					image := rss.ItemImage(item)
					if image == "" && source.Kind == sources.KindMedia && pageFetches < maxBackfillPageFetches {
						pageFetches++
						image = rss.PageImage(context.Background(), item.Link)
					}
					if image != "" {
						if err := articledao.SetArticleImage(item.Link, image); err == nil {
							imagesAdded++
						}
					}
					delete(imageless, item.Link)
				}
				skipped++
				continue
			}

			article := rss.MapToArticle(item, source.Name)
			// Feeds without pictures: the share image of the article page.
			// Only for the press: on a social post or an institution's
			// page, it is an avatar or a logo.
			if article.Image == "" && source.Kind == sources.KindMedia {
				article.Image = rss.PageImage(context.Background(), item.Link)
			}

			analysis, err := ia.AnalyzeContent(article.Title + "\n\n" + article.Description)
			ok := err == nil
			if ok {
				article.Keywords = analysis.Keywords
				article.Topics = analysis.Topics
				article.Countries = analysis.Countries
			} else {
				log.Printf("failed to analyze content for %s: %v", item.Link, err)
				analysisErrors++
			}

			if err := articledao.SaveArticle(article, ok); err != nil {
				log.Printf("failed to save article %s: %v", article.Link, err)
				errorsCount++
				continue
			}
			saved++
			if ok {
				analyzed[item.Link] = true
			}
		}
	}

	rateWorks()

	log.Printf("aggregation done in %s: %d saved, %d already analyzed (skipped), %d images added to existing articles, %d analysis errors, %d other errors",
		time.Since(start).Round(time.Second), saved, skipped, imagesAdded, analysisErrors, errorsCount)
}

func GetArticles(c *gin.Context) {
	articles, err := articledao.GetAllArticles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if articles == nil {
		articles = []models.Article{}
	}

	c.JSON(http.StatusOK, articles)
}
