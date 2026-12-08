package ratings

import "testing"

func TestSameTitle(t *testing.T) {
	cases := []struct {
		found, wanted string
		want          bool
	}{
		{"ELDEN RING™", "Elden Ring", true},
		{"Le Comte de Monte-Cristo", "le comte de monte cristo", true},
		{"Assassin's Creed Shadows", "Assassins Creed Shadows", true},
		{"Dune: Part Two", "Dune", false},
		{"", "", false},
	}
	for _, c := range cases {
		if got := sameTitle(c.found, c.wanted); got != c.want {
			t.Errorf("sameTitle(%q, %q) = %v, want %v", c.found, c.wanted, got, c.want)
		}
	}
}

func TestParseOMDb(t *testing.T) {
	r := omdbResponse{
		Response: "True", Title: "Dune", IMDbID: "tt1160419", IMDbRating: "8.0", IMDbVotes: "1,012,345", Metascore: "74",
		Ratings: []struct {
			Source string `json:"Source"`
			Value  string `json:"Value"`
		}{{"Internet Movie Database", "8.0/10"}, {"Rotten Tomatoes", "83%"}},
	}
	got := parseOMDb(r)
	if len(got) != 3 {
		t.Fatalf("got %d ratings: %+v", len(got), got)
	}
	if got[0].Value != "8.0" || got[0].Score != 80 || got[0].Count != 1012345 || got[0].URL != "https://www.imdb.com/title/tt1160419/" {
		t.Errorf("imdb = %+v", got[0])
	}
	if got[1].Source != "metacritic" || got[1].Score != 74 {
		t.Errorf("metacritic = %+v", got[1])
	}
	if got[2].Value != "83 %" {
		t.Errorf("rotten tomatoes = %+v", got[2])
	}

	none := parseOMDb(omdbResponse{Response: "True", Title: "X", IMDbRating: "N/A", Metascore: "N/A"})
	if len(none) != 0 {
		t.Errorf("N/A scores: got %+v", none)
	}
}

func TestParseOpenCritic(t *testing.T) {
	got := parseOpenCritic(openCriticGame{ID: 14607, Name: "Elden Ring", TopCriticScore: 94.6, Tier: "Mighty", NumTopCriticReviews: 120})
	if len(got) != 1 || got[0].Value != "95" || got[0].URL != "https://opencritic.com/game/14607/elden-ring" || got[0].Note != "Mighty" {
		t.Errorf("got %+v", got)
	}
	if r := parseOpenCritic(openCriticGame{ID: 1, Name: "Upcoming", TopCriticScore: -1}); r != nil {
		t.Errorf("unreviewed game: got %+v", r)
	}
}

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
