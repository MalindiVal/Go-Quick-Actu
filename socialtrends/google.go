package socialtrends

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const googleTrendsURL = "https://trends.google.com/trending/rss?geo=FR"

type googleFeed struct {
	Items []struct {
		Title   string `xml:"title"`
		Traffic string `xml:"https://trends.google.com/trending/rss approx_traffic"`
		PubDate string `xml:"pubDate"`
		News    []struct {
			URL string `xml:"https://trends.google.com/trending/rss news_item_url"`
		} `xml:"https://trends.google.com/trending/rss news_item"`
	} `xml:"channel>item"`
}

// fetchGoogle reads the searches rising in France right now.
func fetchGoogle(ctx context.Context) ([]Item, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, googleTrendsURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Google Trends ne répond pas : %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google Trends a répondu %s", res.Status)
	}
	return parseGoogle(res.Body)
}

func parseGoogle(r interface{ Read([]byte) (int, error) }) ([]Item, error) {
	var feed googleFeed
	if err := xml.NewDecoder(r).Decode(&feed); err != nil {
		return nil, fmt.Errorf("flux Google Trends illisible : %w", err)
	}
	items := make([]Item, 0, len(feed.Items))
	for _, it := range feed.Items {
		title := strings.TrimSpace(it.Title)
		if title == "" {
			continue
		}
		n := parseTraffic(it.Traffic)
		item := Item{
			Title:  title,
			URL:    "https://trends.google.com/trends/explore?geo=FR&q=" + urlQuery(title),
			Weight: n,
		}
		if n > 0 {
			item.Traffic = formatInt(n) + "+ recherches"
		}
		if t, err := time.Parse(time.RFC1123Z, it.PubDate); err == nil {
			item.PublishedAt = t
		} else if t, err := time.Parse("Mon, 2 Jan 2006 15:04:05 -0700", it.PubDate); err == nil {
			item.PublishedAt = t
		}
		items = append(items, item)
	}
	return items, nil
}

// parseTraffic reads "10000+" or "10K+" as a number.
func parseTraffic(s string) int {
	s = strings.TrimSuffix(strings.TrimSpace(strings.ReplaceAll(s, ",", "")), "+")
	mult := 1
	switch {
	case strings.HasSuffix(s, "K"):
		mult, s = 1000, strings.TrimSuffix(s, "K")
	case strings.HasSuffix(s, "M"):
		mult, s = 1000000, strings.TrimSuffix(s, "M")
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n * mult
}

// formatInt writes 10000 as "10 000", the French way.
func formatInt(n int) string {
	s := strconv.Itoa(n)
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteRune(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}
