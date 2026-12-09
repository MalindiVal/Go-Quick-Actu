// Package factcheck looks up the published fact-checks of a subject in
// Google's Fact Check Tools API: claims checked by fact-checkers around
// the world (AFP Factuel, Les Décodeurs, CheckNews...), each with its
// verdict ("Faux", "Trompeur"...), from their ClaimReview markup.
//
// The API needs a free Google Cloud API key, FACTCHECK_API_KEY; without
// it the package does nothing. Only the searched subject is sent.
package factcheck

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

// Review is one fact-check of a claim.
type Review struct {
	Claim      string    `json:"claim"`              // the claim checked
	Claimant   string    `json:"claimant,omitempty"` // who made it, if known
	ClaimDate  time.Time `json:"claim_date,omitempty"`
	Publisher  string    `json:"publisher"`       // the fact-checker
	Title      string    `json:"title,omitempty"` // title of the fact-check
	URL        string    `json:"url"`
	ReviewDate time.Time `json:"review_date,omitempty"`
	// Verdict is the rating as the fact-checker words it ("Faux"...).
	Verdict string `json:"verdict"`
	// Tone sorts the verdict: "false", "mixed", "true" or "other".
	Tone string `json:"tone"`
}

func apiKey() string { return strings.TrimSpace(os.Getenv("FACTCHECK_API_KEY")) }

// Enabled reports whether the API key is set.
func Enabled() bool { return apiKey() != "" }

const (
	endpoint = "https://factchecktools.googleapis.com/v1alpha1/claims:search"
	cacheTTL = time.Hour
	// maxAgeDays bounds how old a checked claim can be: older checks are
	// rarely about the current news, even with the same words.
	maxAgeDays = 365
	pageSize   = 20
)

var (
	client = &http.Client{Timeout: 15 * time.Second}
	mu     sync.Mutex
	cache  = map[string]cached{}
)

type cached struct {
	at      time.Time
	reviews []Review
}

// Search returns the French-language fact-checks about query, most recent
// first, cached for an hour. It returns nil without a key.
func Search(ctx context.Context, query string) ([]Review, error) {
	query = strings.TrimSpace(query)
	if !Enabled() || query == "" {
		return nil, nil
	}
	key := strings.ToLower(query)
	mu.Lock()
	if c, ok := cache[key]; ok && time.Since(c.at) < cacheTTL {
		mu.Unlock()
		return c.reviews, nil
	}
	mu.Unlock()

	q := url.Values{
		"key":          {apiKey()},
		"query":        {query},
		"languageCode": {"fr"},
		"maxAgeDays":   {fmt.Sprint(maxAgeDays)},
		"pageSize":     {fmt.Sprint(pageSize)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		// Never echo the request URL: it carries the key.
		return nil, fmt.Errorf("Google Fact Check : HTTP %s", res.Status)
	}
	var body apiResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, err
	}
	reviews := parse(body)

	mu.Lock()
	cache[key] = cached{at: time.Now(), reviews: reviews}
	mu.Unlock()
	return reviews, nil
}

type apiResponse struct {
	Claims []struct {
		Text        string    `json:"text"`
		Claimant    string    `json:"claimant"`
		ClaimDate   time.Time `json:"claimDate"`
		ClaimReview []struct {
			Publisher struct {
				Name string `json:"name"`
				Site string `json:"site"`
			} `json:"publisher"`
			URL           string    `json:"url"`
			Title         string    `json:"title"`
			ReviewDate    time.Time `json:"reviewDate"`
			TextualRating string    `json:"textualRating"`
			LanguageCode  string    `json:"languageCode"`
		} `json:"claimReview"`
	} `json:"claims"`
}

// parse keeps one review per fact-check URL, in French, with a verdict and
// an http(s) link, most recent first.
func parse(body apiResponse) []Review {
	var out []Review
	seen := map[string]bool{}
	for _, c := range body.Claims {
		for _, r := range c.ClaimReview {
			verdict := strings.TrimSpace(r.TextualRating)
			if verdict == "" || seen[r.URL] || !strings.HasPrefix(r.URL, "http") {
				continue
			}
			if r.LanguageCode != "" && !strings.HasPrefix(r.LanguageCode, "fr") {
				continue
			}
			seen[r.URL] = true
			publisher := r.Publisher.Name
			if publisher == "" {
				publisher = r.Publisher.Site
			}
			out = append(out, Review{
				Claim:      strings.TrimSpace(c.Text),
				Claimant:   strings.TrimSpace(c.Claimant),
				ClaimDate:  c.ClaimDate,
				Publisher:  publisher,
				Title:      strings.TrimSpace(r.Title),
				URL:        r.URL,
				ReviewDate: r.ReviewDate,
				Verdict:    verdict,
				Tone:       Tone(verdict),
			})
		}
	}
	// Plus récent d'abord (date de la vérification, sinon de l'affirmation).
	date := func(r Review) time.Time {
		if !r.ReviewDate.IsZero() {
			return r.ReviewDate
		}
		return r.ClaimDate
	}
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && date(out[j]).After(date(out[j-1])); j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}

// Tone sorts a free-text verdict into "false", "mixed", "true" or "other",
// to color it. Nuanced wordings are checked first: "Partiellement faux"
// and "Plutôt vrai" are mixed, not false or true.
func Tone(verdict string) string {
	v := " " + strings.ToLower(verdict) + " "
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(v, w) {
				return true
			}
		}
		return false
	}
	switch {
	case has("partiel", "plutôt", "en partie", "mitigé", "pas tout à fait", "exagér", "imprécis", "à nuancer", "nuancé", "contexte", "trompeur", "misleading", "half", "mostly"):
		return "mixed"
	case has("faux", "fausse", "false", "infondé", "inexact", "erroné", "manipul", "intox", "fake", "arnaque", "détourné", "montage", "satire", "pas de preuve"):
		return "false"
	case has(" vrai", "true", " exact", "correct", "confirmé"):
		return "true"
	}
	return "other"
}
