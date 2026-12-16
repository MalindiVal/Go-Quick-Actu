package ratings

import (
	"context"
	"log"
	"time"

	"goquickactu/articledao"
	"goquickactu/ia"
	providers "goquickactu/ratings"
)

const (
	workLookback       = 14 * 24 * time.Hour
	maxWorkExtractions = 60
	ratingsMaxAge      = 3 * 24 * time.Hour
	maxRatingsRefresh  = 40
)

type Service struct{}

func NewService() *Service {
	return &Service{}
}

func (s *Service) RateWorks(ctx context.Context) {
	if !providers.Enabled() {
		return
	}

	start := time.Now()
	var works, fetched int

	articles, err := articledao.GetUncheckedCultureArticles(
		time.Now().Add(-workLookback),
		maxWorkExtractions,
	)
	if err != nil {
		log.Printf("ratings: failed to list culture articles: %v", err)
		return
	}

	for _, a := range articles {
		if err := ctx.Err(); err != nil {
			break
		}

		w, found, err := ia.ExtractWork(a.Title, a.Description)
		if err != nil {
			log.Printf("ratings: work extraction failed for %s: %v", a.Link, err)
			continue
		}

		if !found {
			if err := articledao.SaveArticleWork(a.Link, "", "", "", 0); err != nil {
				log.Printf("ratings: %v", err)
			}
			continue
		}

		works++

		if err := articledao.SaveArticleWork(
			a.Link, w.Kind, w.Title, w.OriginalTitle, w.Year,
		); err != nil {
			log.Printf("ratings: %v", err)
			continue
		}

		at, _ := articledao.RatingsFetchedAt(w.Kind, w.Title, w.Year)
		if time.Since(at) < ratingsMaxAge {
			continue
		}

		if s.fetchRatings(ctx, w.Kind, w.Title, w.OriginalTitle, w.Year) {
			fetched++
		}
	}

	if ctx.Err() == nil {
		stale, err := articledao.GetStaleWorks(
			time.Now().Add(-30*24*time.Hour),
			time.Now().Add(-ratingsMaxAge),
			maxRatingsRefresh,
		)
		if err != nil {
			log.Printf("ratings: failed to list stale works: %v", err)
		} else {
			for _, w := range stale {
				if err := ctx.Err(); err != nil {
					break
				}
				if s.fetchRatings(ctx, w.Kind, w.Title, w.OriginalTitle, w.Year) {
					fetched++
				}
			}
		}

		log.Printf(
			"ratings done in %s with %v: %d articles checked, %d works found, %d scores fetched, %d refreshed",
			time.Since(start).Round(time.Second),
			providers.Providers(),
			len(articles), works, fetched, len(stale),
		)
	}
}

func (s *Service) fetchRatings(
	ctx context.Context,
	kind, title, originalTitle string,
	year int,
) bool {
	titles := []string{originalTitle, title}
	rs := providers.Lookup(ctx, kind, titles, year)

	if err := articledao.SaveRatings(kind, title, year, rs); err != nil {
		log.Printf("ratings: failed to save scores of %q: %v", title, err)
		return false
	}

	return len(rs) > 0
}
