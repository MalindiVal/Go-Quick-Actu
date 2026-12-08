// Package socialtrends reads what is trending outside the press: searches
// on Google in France, and the most upvoted posts of French subreddits
// when Reddit API credentials are configured.
//
// X (Twitter) and Facebook offer no free access to their trends: they are
// listed as unavailable rather than scraped.
package socialtrends

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Item is one trending search or post.
type Item struct {
	Title string `json:"title"`
	URL   string `json:"url,omitempty"`
	// Traffic is the platform's own measure, as displayed ("10 000+
	// recherches", "1 234 votes").
	Traffic string `json:"traffic,omitempty"`
	// Weight orders items within a platform (searches, upvotes).
	Weight      int       `json:"weight"`
	Comments    int       `json:"comments,omitempty"`
	Community   string    `json:"community,omitempty"` // subreddit
	PublishedAt time.Time `json:"published_at"`
	// Press tells how much the press covers the subject; nil when no
	// recent article matches.
	Press *Coverage `json:"press,omitempty"`
}

// Coverage is the press coverage matched to a social trend.
type Coverage struct {
	Keyword  string `json:"keyword"`
	Articles int    `json:"articles"`
	Sources  int    `json:"sources"`
}

// Platform is the trends of one platform, or why there are none.
type Platform struct {
	ID        string `json:"id"`
	Label     string `json:"label"`
	Kind      string `json:"kind"` // "search" or "social"
	Available bool   `json:"available"`
	// Reason explains why the platform is unavailable, or the error of
	// the last fetch.
	Reason string `json:"reason,omitempty"`
	Items  []Item `json:"items"`
}

type provider struct {
	id, label, kind string
	// configured returns "" when the provider can run, else why not.
	configured func() string
	fetch      func(ctx context.Context) ([]Item, error)
}

var providers = []provider{
	{id: "google", label: "Google Trends (France)", kind: "search", configured: func() string { return "" }, fetch: fetchGoogle},
	{id: "reddit", label: "Reddit", kind: "social", configured: redditConfigured, fetch: fetchReddit},
}

// unavailable are platforms asked for but closed to free automated access.
var unavailable = []Platform{
	{ID: "x", Label: "X (Twitter)", Kind: "social", Reason: "L'API de X est payante et ne donne plus accès aux tendances gratuitement."},
	{ID: "facebook", Label: "Facebook", Kind: "social", Reason: "Meta ne publie aucune API de tendances."},
}

const (
	cacheTTL = 10 * time.Minute
	// maxItems per platform.
	maxItems = 20
)

var client = &http.Client{Timeout: 20 * time.Second}

const userAgent = "GoQuickActu/1.0 (agregateur d'actualite)"

var cache struct {
	sync.Mutex
	at        time.Time
	platforms []Platform
}

// Fetch returns the trends of every platform, cached for cacheTTL so the
// platforms are not queried on every page view. A failing platform is
// returned with its error instead of failing the whole call.
func Fetch(ctx context.Context) []Platform {
	cache.Lock()
	defer cache.Unlock()
	if cache.platforms != nil && time.Since(cache.at) < cacheTTL {
		return clone(cache.platforms)
	}

	out := make([]Platform, len(providers))
	var wg sync.WaitGroup
	for i, p := range providers {
		out[i] = Platform{ID: p.id, Label: p.label, Kind: p.kind, Items: []Item{}}
		if reason := p.configured(); reason != "" {
			out[i].Reason = reason
			continue
		}
		wg.Add(1)
		go func(i int, p provider) {
			defer wg.Done()
			items, err := p.fetch(ctx)
			if err != nil {
				out[i].Reason = err.Error()
				return
			}
			sort.SliceStable(items, func(a, b int) bool { return items[a].Weight > items[b].Weight })
			if len(items) > maxItems {
				items = items[:maxItems]
			}
			out[i].Available, out[i].Items = true, items
		}(i, p)
	}
	wg.Wait()
	for _, u := range unavailable {
		u.Items = []Item{}
		out = append(out, u)
	}

	// Errors are not cached: the next call retries.
	ok := true
	for _, p := range out[:len(providers)] {
		if !p.Available && providers[indexOf(p.ID)].configured() == "" {
			ok = false
		}
	}
	if ok {
		cache.at, cache.platforms = time.Now(), out
	}
	return clone(out)
}

func indexOf(id string) int {
	for i, p := range providers {
		if p.id == id {
			return i
		}
	}
	return -1
}

// clone copies the platforms and their items, so callers can attach press
// coverage without touching the cache.
func clone(in []Platform) []Platform {
	out := make([]Platform, len(in))
	for i, p := range in {
		p.Items = append([]Item{}, p.Items...)
		out[i] = p
	}
	return out
}
