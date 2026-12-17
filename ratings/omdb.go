package ratings

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
)

type omdbResponse struct {
	Response   string `json:"Response"`
	Error      string `json:"Error"`
	Title      string `json:"Title"`
	Year       string `json:"Year"`
	IMDbID     string `json:"imdbID"`
	IMDbRating string `json:"imdbRating"`
	IMDbVotes  string `json:"imdbVotes"`
	Metascore  string `json:"Metascore"`
	Ratings    []struct {
		Source string `json:"Source"`
		Value  string `json:"Value"`
	} `json:"Ratings"`
}

// omdb looks the title up with its year, then without: a year from the
// article can be the one of a re-release or a sequel's announcement.
func omdb(ctx context.Context, kind, title string, year int) ([]Rating, error) {
	rs, err := omdbYear(ctx, kind, title, year)
	if err == nil && len(rs) == 0 && year > 0 {
		return omdbYear(ctx, kind, title, 0)
	}
	return rs, err
}

func omdbYear(ctx context.Context, kind, title string, year int) ([]Rating, error) {
	typ := "movie"
	if kind == KindSeries {
		typ = "series"
	}
	q := url.Values{"apikey": {omdbKey()}, "t": {title}, "type": {typ}}
	if year > 0 {
		q.Set("y", strconv.Itoa(year))
	}
	var r omdbResponse
	if err := getJSON(ctx, "https://www.omdbapi.com/?"+q.Encode(), nil, &r); err != nil {
		return nil, err
	}
	if r.Response != "True" {
		if strings.Contains(r.Error, "not found") {
			return nil, nil
		}
		return nil, fmt.Errorf("%s", r.Error)
	}
	if !sameTitle(r.Title, title) {
		return nil, nil
	}
	return parseOMDb(r), nil
}

func parseOMDb(r omdbResponse) []Rating {
	var out []Rating
	if v, err := strconv.ParseFloat(r.IMDbRating, 64); err == nil {
		votes, _ := strconv.Atoi(strings.ReplaceAll(r.IMDbVotes, ",", ""))
		out = append(out, Rating{
			Source: "imdb", Label: "IMDb", Value: strconv.FormatFloat(v, 'f', 1, 64), Max: 10,
			Score: int(math.Round(v * 10)), Count: votes, URL: "https://www.imdb.com/title/" + url.PathEscape(r.IMDbID) + "/",
		})
	}
	if v, err := strconv.Atoi(r.Metascore); err == nil {
		out = append(out, Rating{
			Source: "metacritic", Label: "Metacritic", Value: strconv.Itoa(v), Max: 100, Score: v,
			URL: "https://www.metacritic.com/search/" + url.PathEscape(r.Title) + "/",
		})
	}
	for _, x := range r.Ratings {
		if x.Source != "Rotten Tomatoes" {
			continue
		}
		if v, err := strconv.Atoi(strings.TrimSuffix(x.Value, "%")); err == nil {
			out = append(out, Rating{Source: "rotten_tomatoes", Label: "Rotten Tomatoes", Value: strconv.Itoa(v) + " %", Max: 100, Score: v})
		}
	}
	return out
}
