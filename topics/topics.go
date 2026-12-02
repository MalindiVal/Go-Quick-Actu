// Package topics is the canonical taxonomy of news topics/categories the
// application classifies articles into. It is imported both by the ia
// package (to constrain the model's classification) and by the db package
// (to seed the "topics" table), so the two never drift apart.
package topics

import "strings"

var Topics = []string{
	"Politique",
	"Économie",
	"International",
	"Société",
	"Sport",
	"Culture",
	"Sciences & Tech",
	"Santé",
	"Environnement",
	"Faits divers",
}

// IsValid reports whether name is one of the known topics.
func IsValid(name string) bool {
	for _, t := range Topics {
		if t == name {
			return true
		}
	}
	return false
}

// accents folds the accented letters found in topic names, so that a
// query typed without accents ("economie", "sante") still matches.
var accents = strings.NewReplacer("é", "e", "è", "e", "ê", "e", "à", "a", "ç", "c", "ô", "o", "î", "i", "û", "u")

func fold(s string) string {
	return accents.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// Find returns the canonical topic matching name, ignoring case and
// accents ("economie" finds "Économie").
func Find(name string) (string, bool) {
	want := fold(name)
	if want == "" {
		return "", false
	}
	for _, t := range Topics {
		if fold(t) == want {
			return t, true
		}
	}
	return "", false
}
