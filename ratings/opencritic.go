package ratings

import (
	"context"
	"fmt"
	"math"
	"net/url"
	"strconv"
)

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
