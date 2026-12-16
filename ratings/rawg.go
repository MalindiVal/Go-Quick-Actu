package ratings

import (
	"context"
	"net/url"
	"strconv"
)

type rawgResponse struct {
	Results []struct {
		Name       string `json:"name"`
		Slug       string `json:"slug"`
		Released   string `json:"released"`
		Metacritic int    `json:"metacritic"`
	} `json:"results"`
}

func rawg(ctx context.Context, title string, year int) ([]Rating, error) {
	q := url.Values{"key": {rawgKey()}, "search": {title}, "search_precise": {"true"}, "page_size": {"10"}}
	var r rawgResponse
	if err := getJSON(ctx, "https://api.rawg.io/api/games?"+q.Encode(), nil, &r); err != nil {
		return nil, err
	}
	if rs := parseRAWG(r, title, year); rs != nil || year == 0 {
		return rs, nil
	}
	return parseRAWG(r, title, 0), nil
}

func parseRAWG(r rawgResponse, title string, year int) []Rating {
	for _, g := range r.Results {
		if !sameTitle(g.Name, title) || g.Metacritic <= 0 {
			continue
		}
		if year > 0 && len(g.Released) >= 4 && g.Released[:4] != strconv.Itoa(year) {
			continue
		}
		return []Rating{{
			Source: "metacritic", Label: "Metacritic", Value: strconv.Itoa(g.Metacritic), Max: 100, Score: g.Metacritic,
			URL: "https://www.metacritic.com/game/" + url.PathEscape(g.Slug) + "/",
		}}
	}
	return nil
}
