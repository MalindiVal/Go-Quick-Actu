package article

import (
	"context"
	"log"
	"os"
	"strconv"
	"time"

	"goquickactu/ia"
	"goquickactu/internal/sources"
	"goquickactu/rss"
)

const defaultMaxItemsPerFeed = 20
const maxBackfillPageFetches = 300

func maxItemsPerFeed() int {
	n, err := strconv.Atoi(os.Getenv("MAX_ITEMS_PER_FEED"))
	if err == nil && n > 0 {
		return n
	}

	return defaultMaxItemsPerFeed
}

func (s *Service) runAggregation() {
	ctx := context.Background()
	start := time.Now()

	analyzed, err := s.repo.GetAnalyzedLinks(ctx)
	if err != nil {
		log.Printf("aggregation aborted: failed to load analyzed articles: %v", err)
		return
	}

	imageless, err := s.repo.GetImagelessLinks(ctx)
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
				if imageless[item.Link] {
					image := rss.ItemImage(item)

					if image == "" && source.Kind == sources.KindMedia && pageFetches < maxBackfillPageFetches {
						pageFetches++
						image = rss.PageImage(ctx, item.Link)
					}

					if image != "" {
						if err := s.repo.SetArticleImage(ctx, item.Link, image); err == nil {
							imagesAdded++
						}
					}

					delete(imageless, item.Link)
				}

				skipped++
				continue
			}

			article := rss.MapToArticle(item, source.Name)

			if article.Image == "" && source.Kind == sources.KindMedia {
				article.Image = rss.PageImage(ctx, item.Link)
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

			if err := s.repo.SaveArticle(ctx, article, ok); err != nil {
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

	// À réintégrer ici si rateWorks() est déplacée
	// ou rendue accessible depuis le package article.

	log.Printf(
		"aggregation done in %s: %d saved, %d already analyzed (skipped), %d images added to existing articles, %d analysis errors, %d other errors",
		time.Since(start).Round(time.Second),
		saved,
		skipped,
		imagesAdded,
		analysisErrors,
		errorsCount,
	)
}
