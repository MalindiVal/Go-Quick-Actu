package ia

import (
	"testing"

	"goquickactu/models"
)

func TestDateChecker(t *testing.T) {
	check := dateChecker([]models.Article{{Title: "Manifestation samedi", Description: "Entré en fonction jeudi 10 Décembre."}})
	for text, want := range map[string]string{
		"Appel à manifester samedi 11 décembre contre lui.": "Appel à manifester samedi contre lui.",
		"En poste depuis jeudi 10 décembre.":                "En poste depuis jeudi 10 décembre.",
		"Rendez-vous samedi.":                               "Rendez-vous samedi.",
	} {
		if got := check(text); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
