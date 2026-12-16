package ratings

import "testing"

func TestParseRAWG(t *testing.T) {
	var r rawgResponse
	r.Results = append(r.Results,
		struct {
			Name       string `json:"name"`
			Slug       string `json:"slug"`
			Released   string `json:"released"`
			Metacritic int    `json:"metacritic"`
		}{"Elden Ring Nightreign", "elden-ring-nightreign", "2025-05-30", 77},
		struct {
			Name       string `json:"name"`
			Slug       string `json:"slug"`
			Released   string `json:"released"`
			Metacritic int    `json:"metacritic"`
		}{"Elden Ring", "elden-ring", "2022-02-25", 94},
	)
	got := parseRAWG(r, "Elden Ring", 0)
	if len(got) != 1 || got[0].Score != 94 || got[0].URL != "https://www.metacritic.com/game/elden-ring/" {
		t.Errorf("got %+v", got)
	}
	if got := parseRAWG(r, "Elden Ring", 2019); got != nil {
		t.Errorf("wrong year: got %+v", got)
	}
}
