package factcheck

import (
	"encoding/json"
	"testing"
)

func TestTone(t *testing.T) {
	cases := map[string]string{
		"Faux":               "false",
		"FAUX":               "false",
		"Infondé":            "false",
		"Partiellement faux": "mixed",
		"Trompeur":           "mixed",
		"Plutôt vrai":        "mixed",
		"Manque de contexte": "mixed",
		"Vrai":               "true",
		"C'est exact":        "true",
		"Inexact":            "false",
		"Satire":             "false",
		"Invérifiable":       "other",
	}
	for verdict, want := range cases {
		if got := Tone(verdict); got != want {
			t.Errorf("Tone(%q) = %q, want %q", verdict, got, want)
		}
	}
}

// Extrait au format de l'API claims:search.
const sample = `{"claims": [
 {"text": "La France a le taux de prélèvements le plus élevé au monde", "claimant": "Le président du Medef", "claimDate": "2026-12-01T00:00:00Z",
  "claimReview": [
   {"publisher": {"name": "franceinfo", "site": "francetvinfo.fr"}, "url": "https://www.franceinfo.fr/vrai-ou-fake/a.html", "title": "Les entreprises françaises sont-elles les plus taxées ?", "reviewDate": "2026-12-08T10:00:00Z", "textualRating": "Plutôt faux", "languageCode": "fr"},
   {"publisher": {"name": "PolitiFact"}, "url": "https://example.com/en", "textualRating": "False", "languageCode": "en"}
  ]},
 {"text": "Un tsunami frappe la côte méditerranéenne", "claimReview": [
   {"publisher": {"site": "20minutes.fr"}, "url": "https://www.20minutes.fr/b", "reviewDate": "2026-12-08T12:00:00Z", "textualRating": "Faux", "languageCode": "fr"},
   {"publisher": {"site": "20minutes.fr"}, "url": "https://www.20minutes.fr/b", "textualRating": "Faux", "languageCode": "fr"},
   {"publisher": {"site": "x.fr"}, "url": "javascript:alert(1)", "textualRating": "Faux", "languageCode": "fr"}
  ]}
]}`

func TestParse(t *testing.T) {
	var body apiResponse
	if err := json.Unmarshal([]byte(sample), &body); err != nil {
		t.Fatal(err)
	}
	got := parse(body)
	if len(got) != 2 {
		t.Fatalf("got %d reviews: %+v", len(got), got)
	}
	if got[0].Publisher != "20minutes.fr" || got[0].Tone != "false" {
		t.Errorf("first = %+v", got[0])
	}
	if got[1].Claimant != "Le président du Medef" || got[1].Verdict != "Plutôt faux" || got[1].Tone != "mixed" {
		t.Errorf("second = %+v", got[1])
	}
}
