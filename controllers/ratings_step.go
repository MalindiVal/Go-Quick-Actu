package controllers

import (
	"context"
	"log"
	"time"

	"goquickactu/articledao"
	"goquickactu/ia"
	"goquickactu/ratings"
)

const (
	// workLookback is how old an article can be to get its work's scores.
	workLookback = 14 * 24 * time.Hour
	// maxWorkExtractions bounds the AI calls of one run for this step.
	maxWorkExtractions = 60
	// ratingsMaxAge: the scores of a recent release still move.
	ratingsMaxAge = 3 * 24 * time.Hour
	// maxRatingsRefresh bounds the score refreshes of one run, to stay
	// within the providers' free quotas.
	maxRatingsRefresh = 40
)

// rateWorks finds the film, series or game of the culture articles not yet
// checked, then fetches (or refreshes) their scores. It does nothing when
// no ratings provider has a key: the AI calls would be wasted.
func rateWorks() {
	if !ratings.Enabled() {
		return
	}
	ctx := context.Background()
	start := time.Now()
	var works, fetched int

	articles, err := articledao.GetUncheckedCultureArticles(time.Now().Add(-workLookback), maxWorkExtractions)
	if err != nil {
		log.Printf("ratings: failed to list culture articles: %v", err)
		return
	}
	for _, a := range articles {
		w, found, err := ia.ExtractWork(a.Title, a.Description)
		if err != nil {
			log.Printf("ratings: work extraction failed for %s: %v", a.Link, err)
			continue // retried next run
		}
		if !found {
			if err := articledao.SaveArticleWork(a.Link, "", "", "", 0); err != nil {
				log.Printf("ratings: %v", err)
			}
			continue
		}
		works++
		if err := articledao.SaveArticleWork(a.Link, w.Kind, w.Title, w.OriginalTitle, w.Year); err != nil {
			log.Printf("ratings: %v", err)
			continue
		}
		at, _ := articledao.RatingsFetchedAt(w.Kind, w.Title, w.Year)
		if time.Since(at) < ratingsMaxAge {
			continue
		}
		if fetchRatings(ctx, w.Kind, w.Title, w.OriginalTitle, w.Year) {
			fetched++
		}
	}

	stale, err := articledao.GetStaleWorks(time.Now().Add(-30*24*time.Hour), time.Now().Add(-ratingsMaxAge), maxRatingsRefresh)
	if err != nil {
		log.Printf("ratings: failed to list stale works: %v", err)
	}
	for _, w := range stale {
		if fetchRatings(ctx, w.Kind, w.Title, w.OriginalTitle, w.Year) {
			fetched++
		}
	}

	log.Printf("ratings done in %s with %v: %d articles checked, %d works found, %d scores fetched, %d refreshed",
		time.Since(start).Round(time.Second), ratings.Providers(), len(articles), works, fetched, len(stale))
}

func fetchRatings(ctx context.Context, kind, title, originalTitle string, year int) bool {
	// The original title first: these databases are in English.
	titles := []string{originalTitle, title}
	rs := ratings.Lookup(ctx, kind, titles, year)
	if err := articledao.SaveRatings(kind, title, year, rs); err != nil {
		log.Printf("ratings: failed to save scores of %q: %v", title, err)
		return false
	}
	return len(rs) > 0
}
