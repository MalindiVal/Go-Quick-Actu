package keywords

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	wikipediaAPI = "https://fr.wikipedia.org/w/api.php"
	// maxDefinitionRunes bounds a definition taken from an introduction.
	maxDefinitionRunes = 240
	minDefinitionRunes = 40
)

var httpClient = &http.Client{Timeout: 15 * time.Second}

// page is what Wikipedia says of a keyword.
type page struct {
	Definition string
	URL        string
}

type wikipediaAnswer struct {
	Query struct {
		Normalized []rename `json:"normalized"`
		Redirects  []rename `json:"redirects"`
		Pages      []struct {
			Title       string            `json:"title"`
			Missing     bool              `json:"missing"`
			Description string            `json:"description"`
			Extract     string            `json:"extract"`
			URL         string            `json:"canonicalurl"`
			Props       map[string]string `json:"pageprops"`
		} `json:"pages"`
	} `json:"query"`
}

type rename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// lookUp returns the French Wikipedia page of each title that has one, by
// title. At most 20 titles. Disambiguation pages are left out: they do
// not tell which sense is meant.
func lookUp(ctx context.Context, titles []string) (map[string]page, error) {
	q := url.Values{
		"action": {"query"}, "format": {"json"}, "formatversion": {"2"}, "redirects": {"1"},
		"prop": {"extracts|description|pageprops|info"}, "ppprop": {"disambiguation"}, "inprop": {"url"},
		"exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"20"},
		"titles": {strings.Join(titles, "|")},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, wikipediaAPI+"?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "news-glossary/1.0")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("wikipedia: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("wikipedia: HTTP %d", resp.StatusCode)
	}
	var answer wikipediaAnswer
	if err := json.NewDecoder(resp.Body).Decode(&answer); err != nil {
		return nil, fmt.Errorf("wikipedia: %w", err)
	}
	return answer.byTitle(titles), nil
}

// byTitle follows the renames Wikipedia applied to the titles asked.
func (a wikipediaAnswer) byTitle(titles []string) map[string]page {
	renamed := map[string]string{}
	for _, r := range append(a.Query.Normalized, a.Query.Redirects...) {
		renamed[r.From] = r.To
	}
	pages := map[string]page{}
	for _, p := range a.Query.Pages {
		_, ambiguous := p.Props["disambiguation"]
		if d := definition(p.Extract, p.Description); d != "" && !p.Missing && !ambiguous {
			pages[p.Title] = page{d, p.URL}
		}
	}
	out := map[string]page{}
	for _, t := range titles {
		final := t
		// Normalization, then at most a redirect.
		for range 2 {
			if to, ok := renamed[final]; ok {
				final = to
			}
		}
		if p, ok := pages[final]; ok {
			out[t] = p
		}
	}
	return out
}

var (
	// Pronunciations, dates and foreign names. Applied until none is left,
	// since they can be nested.
	parentheses = regexp.MustCompile(`\s*\([^()]*\)`)
	sentenceEnd = regexp.MustCompile(`\.(\s+|$)`)
	spaces      = regexp.MustCompile(`\s+`)
)

// definition returns the first sentences of an introduction when they are
// short enough, otherwise the one-line description of the page.
func definition(extract, description string) string {
	for {
		shorter := parentheses.ReplaceAllString(extract, "")
		if shorter == extract {
			break
		}
		extract = shorter
	}
	// The end of the first paragraph ends the definition.
	extract, _, _ = strings.Cut(strings.TrimSpace(extract), "\n")
	extract = spaces.ReplaceAllString(extract, " ")
	extract = strings.ReplaceAll(extract, " ,", ",")

	best := ""
	for _, end := range sentenceEnd.FindAllStringIndex(extract, -1) {
		candidate := extract[:end[0]+1]
		// A parenthesis left here was never closed in the page.
		if utf8.RuneCountInString(candidate) > maxDefinitionRunes || strings.Contains(candidate, "(") {
			break
		}
		best = candidate
	}
	if utf8.RuneCountInString(best) >= minDefinitionRunes {
		return best
	}

	description = strings.TrimSpace(description)
	if description == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(description)
	return string(unicode.ToUpper(first)) + strings.TrimSuffix(description[size:], ".") + "."
}
