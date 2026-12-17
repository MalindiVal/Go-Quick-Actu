package keywords

import (
	"testing"

	"goquickactu/ia"
	"goquickactu/models"
)

func TestSpelling(t *testing.T) {
	articles := []models.Article{
		{Keywords: []string{"Emmanuel Macron", "budget"}},
		{Keywords: []string{"emmanuel macron"}},
	}
	if got := spelling("emmanuel  macron", articles); got != "Emmanuel Macron" {
		t.Errorf("got %q", got)
	}
	if got := spelling("a|b", nil); got != "a b" {
		t.Errorf("got %q", got)
	}
}

func TestTitleCase(t *testing.T) {
	if got := titleCase("jean-luc mélenchon"); got != "Jean-Luc Mélenchon" {
		t.Errorf("got %q", got)
	}
}

func TestMerge(t *testing.T) {
	p := page{"Définition.", "u"}
	full := func(category string) Definition { return Definition{category, "Définition.", "u"} }
	for name, tc := range map[string]struct {
		keyword string
		proper  bool
		class   ia.KeywordClass
		want    Definition
	}{
		"kept":                       {"Israël", false, ia.KeywordClass{Category: "Lieu", SameSense: true}, full("Lieu")},
		"namesake":                   {"Orange", false, ia.KeywordClass{Category: "Produit"}, Definition{Category: "Produit"}},
		"common noun is no affair":   {"enquête", false, ia.KeywordClass{Category: "Affaire", SameSense: true}, full("Thème")},
		"unknown category":           {"football", false, ia.KeywordClass{SameSense: true}, full("Thème")},
		"named affair":               {"affaire Dreyfus", false, ia.KeywordClass{Category: "Affaire", SameSense: true}, full("Affaire")},
		"proper name, careless case": {"marine le pen", true, ia.KeywordClass{Category: "Personnalité", SameSense: true}, full("Personnalité")},
		"common noun, capitals page": {"vie privée", true, ia.KeywordClass{Category: "Thème", SameSense: true}, Definition{Category: "Thème"}},
	} {
		if got := merge(tc.keyword, p, tc.proper, tc.class); got != tc.want {
			t.Errorf("%s: got %+v, want %+v", name, got, tc.want)
		}
	}
}

func TestIsDate(t *testing.T) {
	for key, want := range map[string]bool{"2027": true, "décembre 2026": true, "49.3": false, "présidentielle 2027": false} {
		if isDate(key) != want {
			t.Errorf("isDate(%q) = %v", key, !want)
		}
	}
}
