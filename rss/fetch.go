package rss

import (
	"context"
	"time"

	"github.com/mmcdole/gofeed"
)

// userAgent identifies the aggregator: several institutional sites and
// fediverse instances refuse requests that come without one.
const userAgent = "Mozilla/5.0 (compatible; GoQuickActu/1.0; +https://github.com/MalindiVal/Go-Quick-Actu)"

// FetchFeed downloads and parses an RSS or Atom feed.
func FetchFeed(url string) ([]*gofeed.Item, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	parser := gofeed.NewParser()
	parser.UserAgent = userAgent
	feed, err := parser.ParseURLWithContext(url, ctx)
	if err != nil {
		return nil, err
	}
	return feed.Items, nil
}
