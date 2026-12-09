// Package countries names the countries an article is about. They are
// stored as ISO 3166-1 alpha-2 codes ("FR", "US", "GB"...); the names, in
// French, come from the CLDR data of golang.org/x/text, so the list needs
// no upkeep.
package countries

import (
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

// MaxPerArticle is the most countries kept for one article, main first.
const MaxPerArticle = 3

// Country is one country, with its code and French name.
type Country struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

var (
	// names maps a code to its French name.
	names = map[string]string{}
	// byKey maps a normalized French name, or an alias, to a code.
	byKey = map[string]string{}
)

// aliases are the other names the model, or the press, gives to some
// countries. Keys are normalized (see key).
var aliases = map[string]string{
	"usa":                              "US",
	"etats unis":                       "US",
	"etats unis d amerique":            "US",
	"amerique":                         "US",
	"uk":                               "GB",
	"angleterre":                       "GB",
	"ecosse":                           "GB",
	"pays de galles":                   "GB",
	"irlande du nord":                  "GB",
	"grande bretagne":                  "GB",
	"royaume uni":                      "GB",
	"russie":                           "RU",
	"federation de russie":             "RU",
	"coree du sud":                     "KR",
	"coree du nord":                    "KP",
	"palestine":                        "PS",
	"gaza":                             "PS",
	"bande de gaza":                    "PS",
	"cisjordanie":                      "PS",
	"chine":                            "CN",
	"taiwan":                           "TW",
	"hong kong":                        "HK",
	"vatican":                          "VA",
	"saint siege":                      "VA",
	"republique tcheque":               "CZ",
	"tchequie":                         "CZ",
	"birmanie":                         "MM",
	"myanmar":                          "MM",
	"cote d ivoire":                    "CI",
	"rdc":                              "CD",
	"republique democratique du congo": "CD",
	"congo kinshasa":                   "CD",
	"congo brazzaville":                "CG",
	"emirats":                          "AE",
	"emirats arabes unis":              "AE",
	"pays bas":                         "NL",
	"hollande":                         "NL",
	"macedoine":                        "MK",
	"kosovo":                           "XK",
	"iran":                             "IR",
	"syrie":                            "SY",
	"turquie":                          "TR",
	"moldavie":                         "MD",
	"bielorussie":                      "BY",
	"eswatini":                         "SZ",
	"cap vert":                         "CV",
}

// retired are codes x/text knows that are not, or no longer, countries of
// ISO 3166-1: withdrawn codes (FX, "France métropolitaine", would take
// France's name), reserved ones and groupings (UN, EZ...).
var retired = map[string]bool{
	"AN": true, "BU": true, "CS": true, "DD": true, "DY": true, "FX": true, "HV": true,
	"NH": true, "NT": true, "RH": true, "SU": true, "TP": true, "UK": true, "VD": true,
	"YD": true, "YU": true, "ZR": true, "NQ": true, "CT": true, "JT": true, "PU": true,
	"WK": true, "MI": true, "PZ": true, "UN": true, "EZ": true, "EU": true, "QO": true,
	"EA": true, "IC": true, "DG": true, "CP": true, "AC": true, "TA": true,
}

// usualNames replaces a few CLDR names with the ones the French press uses.
var usualNames = map[string]string{
	"HK": "Hong Kong",
	"MO": "Macao",
	"VA": "Vatican",
	"MM": "Birmanie",
	"SZ": "Eswatini",
	"MK": "Macédoine du Nord",
	"BN": "Brunei",
	"FM": "Micronésie",
	"CD": "République démocratique du Congo",
	"CG": "Congo",
}

func init() {
	fr := display.French.Regions()
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			code := string([]rune{a, b})
			r, err := language.ParseRegion(code)
			if err != nil || !r.IsCountry() || r.String() != code || retired[code] {
				continue
			}
			name := fr.Name(r)
			if name == "" || name == code {
				continue
			}
			byKey[key(name)] = code
			if usual, ok := usualNames[code]; ok {
				name = usual
				byKey[key(name)] = code
			}
			names[code] = name
		}
	}
	// Kosovo has a user-assigned code, which x/text does not list.
	if _, ok := names["XK"]; !ok {
		names["XK"] = "Kosovo"
	}
	for k, code := range aliases {
		if _, ok := names[code]; ok {
			byKey[k] = code
		}
	}
}

var stripMarks = transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)

// key normalizes a country name for lookup: lower case, no accents, words
// separated by single spaces ("Côte d’Ivoire" → "cote d ivoire").
func key(s string) string {
	s, _, _ = transform.String(stripMarks, strings.ToLower(s))
	fields := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	s = strings.Join(fields, " ")
	// "la France", "les États-Unis", "l'Iran".
	for _, article := range []string{"la ", "le ", "les ", "l "} {
		if rest, ok := strings.CutPrefix(s, article); ok {
			if _, known := byKey[rest]; known {
				return rest
			}
		}
	}
	return s
}

// Code returns the code of a country given by its French name, an alias
// or its code; ok is false when it is not a known country.
func Code(s string) (code string, ok bool) {
	s = strings.TrimSpace(s)
	if up := strings.ToUpper(s); len(up) == 2 {
		if _, ok := names[up]; ok {
			return up, true
		}
	}
	code, ok = byKey[key(s)]
	return code, ok
}

// Name returns the French name of a code, "" if unknown.
func Name(code string) string { return names[strings.ToUpper(code)] }

// Normalize turns the model's answer into codes: known countries only,
// without duplicates, in order, at most MaxPerArticle.
func Normalize(raw []string) []string {
	out := make([]string, 0, MaxPerArticle)
	seen := map[string]bool{}
	for _, s := range raw {
		code, ok := Code(s)
		if !ok || seen[code] {
			continue
		}
		seen[code] = true
		out = append(out, code)
		if len(out) == MaxPerArticle {
			break
		}
	}
	return out
}

// All returns every known country, sorted by French name.
func All() []Country {
	out := make([]Country, 0, len(names))
	for code, name := range names {
		out = append(out, Country{code, name})
	}
	sort.Slice(out, func(i, j int) bool { return key(out[i].Name) < key(out[j].Name) })
	return out
}
