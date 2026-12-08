package socialtrends

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Reddit refuses anonymous automated reads: its official API needs an
// application (free, created at https://www.reddit.com/prefs/apps, type
// "script"), whose id and secret go in REDDIT_CLIENT_ID and
// REDDIT_CLIENT_SECRET. Only public data is read (application-only
// OAuth, no user account).

func redditConfigured() string {
	if os.Getenv("REDDIT_CLIENT_ID") == "" || os.Getenv("REDDIT_CLIENT_SECRET") == "" {
		return "Reddit n'autorise que son API officielle : renseignez REDDIT_CLIENT_ID et REDDIT_CLIENT_SECRET (application gratuite sur reddit.com/prefs/apps)."
	}
	return ""
}

// redditSubreddits are the communities read, from REDDIT_SUBREDDITS
// (comma-separated, default "france").
func redditSubreddits() []string {
	var out []string
	for _, s := range strings.Split(os.Getenv("REDDIT_SUBREDDITS"), ",") {
		s = strings.TrimPrefix(strings.TrimSpace(s), "r/")
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		out = []string{"france"}
	}
	return out
}

func redditUserAgent() string {
	if ua := strings.TrimSpace(os.Getenv("REDDIT_USER_AGENT")); ua != "" {
		return ua
	}
	return "server:goquickactu:1.0"
}

var redditToken struct {
	sync.Mutex
	value   string
	expires time.Time
}

func redditAccessToken(ctx context.Context) (string, error) {
	redditToken.Lock()
	defer redditToken.Unlock()
	if redditToken.value != "" && time.Now().Before(redditToken.expires) {
		return redditToken.value, nil
	}

	form := url.Values{"grant_type": {"client_credentials"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://www.reddit.com/api/v1/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(os.Getenv("REDDIT_CLIENT_ID"), os.Getenv("REDDIT_CLIENT_SECRET"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", redditUserAgent())
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("Reddit ne répond pas : %w", err)
	}
	defer res.Body.Close()
	var body struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil || body.AccessToken == "" {
		return "", fmt.Errorf("authentification Reddit refusée (%s %s) : vérifiez REDDIT_CLIENT_ID et REDDIT_CLIENT_SECRET", res.Status, body.Error)
	}
	redditToken.value = body.AccessToken
	// Renewed a minute early, so a token never expires mid-request.
	redditToken.expires = time.Now().Add(time.Duration(body.ExpiresIn)*time.Second - time.Minute)
	return body.AccessToken, nil
}

type redditListing struct {
	Data struct {
		Children []struct {
			Data struct {
				Title       string  `json:"title"`
				Permalink   string  `json:"permalink"`
				Score       int     `json:"score"`
				NumComments int     `json:"num_comments"`
				Subreddit   string  `json:"subreddit"`
				CreatedUTC  float64 `json:"created_utc"`
				Stickied    bool    `json:"stickied"`
				Over18      bool    `json:"over_18"`
			} `json:"data"`
		} `json:"children"`
	} `json:"data"`
}

// fetchReddit reads the most upvoted posts of the day of each subreddit.
func fetchReddit(ctx context.Context) ([]Item, error) {
	token, err := redditAccessToken(ctx)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, sub := range redditSubreddits() {
		u := "https://oauth.reddit.com/r/" + url.PathEscape(sub) + "/top?t=day&limit=25&raw_json=1"
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("User-Agent", redditUserAgent())
		res, err := client.Do(req)
		if err != nil {
			return nil, fmt.Errorf("Reddit ne répond pas : %w", err)
		}
		var listing redditListing
		err = json.NewDecoder(res.Body).Decode(&listing)
		res.Body.Close()
		if res.StatusCode != http.StatusOK || err != nil {
			return nil, fmt.Errorf("r/%s : Reddit a répondu %s", sub, res.Status)
		}
		items = append(items, parseReddit(listing)...)
	}
	return items, nil
}

func parseReddit(l redditListing) []Item {
	var items []Item
	for _, c := range l.Data.Children {
		d := c.Data
		// Pinned moderation posts and adult content are not news trends.
		if d.Stickied || d.Over18 || strings.TrimSpace(d.Title) == "" {
			continue
		}
		items = append(items, Item{
			Title:       strings.TrimSpace(d.Title),
			URL:         "https://www.reddit.com" + d.Permalink,
			Traffic:     formatInt(d.Score) + " votes",
			Weight:      d.Score,
			Comments:    d.NumComments,
			Community:   "r/" + d.Subreddit,
			PublishedAt: time.Unix(int64(d.CreatedUTC), 0).UTC(),
		})
	}
	return items
}

func urlQuery(s string) string { return url.QueryEscape(s) }
