package background

import (
	"encoding/json"
	"slices"
	"testing"
	"time"

	"goquickactu/ia"
	"goquickactu/models"
)

func TestPassages(t *testing.T) {
	var got []passage
	for _, content := range []string{
		`{"keyword":"Budget","articles_used":[{"link":"a"}],"synthesis":{"summary":"S1"}}`,
		`{"stories":[{"title":"T","summary":"S2","articles":[{"link":"b"}]},{"title":"vide","summary":""}]}`,
	} {
		var d document
		if err := json.Unmarshal([]byte(content), &d); err != nil {
			t.Fatal(err)
		}
		got = append(got, d.passages(time.Now())...)
	}
	if len(got) != 2 || got[0].Summary != "S1" || got[0].keyword != "Budget" || got[1].Title != "T" || got[1].links[0].Link != "b" {
		t.Fatalf("got %+v", got)
	}
}

func TestPick(t *testing.T) {
	now := time.Now()
	p := func(title, keyword string, age time.Duration, links ...string) passage {
		out := passage{Background: ia.Background{Date: now.Add(-age), Title: title, Summary: "s"}, keyword: keyword}
		for _, l := range links {
			out.links = append(out.links, link{l})
		}
		return out
	}
	passages := []passage{
		p("Sans rapport", "", time.Hour, "z"),
		p("Un article commun", "", time.Hour, "a"),
		p("Deux articles communs", "", 3*time.Hour, "a", "b"),
		p("deux articles  communs", "", 5*time.Hour, "a", "b"),
		p("Israël", "Israël", 48*time.Hour, "ancien"),
	}

	var titles []string
	for _, b := range pick(passages, "israël", []models.Article{{Link: "a"}, {Link: "b"}}) {
		titles = append(titles, b.Title)
	}
	want := []string{"Israël", "Deux articles communs", "Un article commun"}
	if !slices.Equal(titles, want) {
		t.Fatalf("got %q, want %q", titles, want)
	}
}
