package countries

import (
	"reflect"
	"testing"
)

func TestCode(t *testing.T) {
	cases := map[string]string{
		"France":             "FR",
		"france":             "FR",
		"États-Unis":         "US",
		"Etats-Unis":         "US",
		"les États-Unis":     "US",
		"USA":                "US",
		"Royaume-Uni":        "GB",
		"Angleterre":         "GB",
		"Allemagne":          "DE",
		"Côte d’Ivoire":      "CI",
		"Côte d'Ivoire":      "CI",
		"Ukraine":            "UA",
		"Russie":             "RU",
		"Chine":              "CN",
		"Israël":             "IL",
		"Gaza":               "PS",
		"l'Iran":             "IR",
		"RDC":                "CD",
		"Japon":              "JP",
		"Brésil":             "BR",
		"Corée du Sud":       "KR",
		"de":                 "DE",
		"Nouvelle-Calédonie": "NC",
		"Pays-Bas":           "NL",
	}
	for in, want := range cases {
		if got, ok := Code(in); !ok || got != want {
			t.Errorf("Code(%q) = %q, %v ; attendu %q", in, got, ok, want)
		}
	}
	for _, in := range []string{"", "Europe", "Union européenne", "Monde", "Paris", "International"} {
		if got, ok := Code(in); ok {
			t.Errorf("Code(%q) = %q, attendu : pas un pays", in, got)
		}
	}
}

func TestNormalize(t *testing.T) {
	got := Normalize([]string{"Ukraine", "Russie", "ukraine", "Europe", "États-Unis", "France"})
	want := []string{"UA", "RU", "US"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Normalize = %v, attendu %v", got, want)
	}
}

func TestNames(t *testing.T) {
	if Name("FR") != "France" || Name("us") != "États-Unis" || Name("GB") != "Royaume-Uni" {
		t.Errorf("noms : %q %q %q", Name("FR"), Name("US"), Name("GB"))
	}
	if n := len(All()); n < 190 {
		t.Errorf("%d pays seulement", n)
	}
}
