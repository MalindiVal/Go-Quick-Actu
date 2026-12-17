package ratings

import "testing"

func TestParseOpenCritic(t *testing.T) {
	got := parseOpenCritic(openCriticGame{ID: 14607, Name: "Elden Ring", TopCriticScore: 94.6, Tier: "Mighty", NumTopCriticReviews: 120})
	if len(got) != 1 || got[0].Value != "95" || got[0].URL != "https://opencritic.com/game/14607/elden-ring" || got[0].Note != "Mighty" {
		t.Errorf("got %+v", got)
	}
	if r := parseOpenCritic(openCriticGame{ID: 1, Name: "Upcoming", TopCriticScore: -1}); r != nil {
		t.Errorf("unreviewed game: got %+v", r)
	}
}
