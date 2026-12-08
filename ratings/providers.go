package ratings

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func getJSON(ctx context.Context, u string, headers map[string]string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "GoQuickActu/1.0")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusNotFound {
		return errNotFound
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %s", res.Status)
	}
	return json.NewDecoder(res.Body).Decode(out)
}

var errNotFound = fmt.Errorf("not found")

// ---------- OMDb : IMDb, Metacritic, Rotten Tomatoes ----------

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

// ---------- OpenCritic (API officielle sur RapidAPI) ----------

const openCriticHost = "opencritic-api.p.rapidapi.com"

func openCriticHeaders() map[string]string {
	return map[string]string{"X-RapidAPI-Key": openCriticKey(), "X-RapidAPI-Host": openCriticHost}
}

type openCriticGame struct {
	ID                  int     `json:"id"`
	Name                string  `json:"name"`
	TopCriticScore      float64 `json:"topCriticScore"`
	Tier                string  `json:"tier"`
	NumTopCriticReviews int     `json:"numTopCriticReviews"`
	PercentRecommended  float64 `json:"percentRecommended"`
}

func openCritic(ctx context.Context, title string) ([]Rating, error) {
	var found []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	}
	u := "https://" + openCriticHost + "/game/search?" + url.Values{"criteria": {title}}.Encode()
	if err := getJSON(ctx, u, openCriticHeaders(), &found); err != nil {
		if err == errNotFound {
			return nil, nil
		}
		return nil, err
	}
	id := 0
	for _, g := range found {
		if sameTitle(g.Name, title) {
			id = g.ID
			break
		}
	}
	if id == 0 {
		return nil, nil
	}
	var g openCriticGame
	if err := getJSON(ctx, "https://"+openCriticHost+"/game/"+strconv.Itoa(id), openCriticHeaders(), &g); err != nil {
		return nil, err
	}
	return parseOpenCritic(g), nil
}

func parseOpenCritic(g openCriticGame) []Rating {
	// Unreleased or not yet reviewed: OpenCritic gives -1.
	if g.TopCriticScore <= 0 {
		return nil
	}
	v := int(math.Round(g.TopCriticScore))
	return []Rating{{
		Source: "opencritic", Label: "OpenCritic", Value: strconv.Itoa(v), Max: 100, Score: v,
		Count: g.NumTopCriticReviews, Note: g.Tier,
		URL: fmt.Sprintf("https://opencritic.com/game/%d/%s", g.ID, slug(g.Name)),
	}}
}

// ---------- RAWG : Metacritic des jeux ----------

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
