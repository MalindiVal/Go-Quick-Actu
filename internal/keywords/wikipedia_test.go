package keywords

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDefinition(t *testing.T) {
	for name, tc := range map[string]struct{ extract, description, want string }{
		"first sentences, without parentheses": {
			"Emmanuel Macron ([ɛmanɥɛl (x)] ), né le 21 décembre 1977 à Amiens (Somme), est un homme d'État français. Il est président.\nSorti de l'ENA en 2004.",
			"homme d'État français",
			"Emmanuel Macron, né le 21 décembre 1977 à Amiens, est un homme d'État français. Il est président.",
		},
		"too long: description": {
			"Israël est " + strings.Repeat("long ", 60) + ".",
			"État du Proche-Orient",
			"État du Proche-Orient.",
		},
		"unclosed parenthesis": {"La Knesset (en hébreu : X est le parlement de l'État d'Israël.", "parlement d'Israël", "Parlement d'Israël."},
		"accented capital":     {"", "élection", "Élection."},
		"nothing":              {"", "", ""},
	} {
		if got := definition(tc.extract, tc.description); got != tc.want {
			t.Errorf("%s: got %q, want %q", name, got, tc.want)
		}
	}
}

func TestByTitle(t *testing.T) {
	var a wikipediaAnswer
	if err := json.Unmarshal([]byte(`{"query":{
		"normalized":[{"from":"présidentielle","to":"Présidentielle"}],
		"redirects":[{"from":"Présidentielle","to":"Élection présidentielle"}],
		"pages":[
			{"title":"Élection présidentielle","description":"type d'élection","canonicalurl":"u"},
			{"title":"RN","description":"page d'homonymie","pageprops":{"disambiguation":""}},
			{"title":"Inconnu","missing":true}
		]}}`), &a); err != nil {
		t.Fatal(err)
	}
	got := a.byTitle([]string{"présidentielle", "RN", "Inconnu"})
	if len(got) != 1 || got["présidentielle"] != (page{"Type d'élection.", "u"}) {
		t.Fatalf("got %+v", got)
	}
}
