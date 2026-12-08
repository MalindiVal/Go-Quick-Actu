// Package topics is the canonical taxonomy of news types the application
// classifies articles into. It is imported both by the ia package (to
// constrain the model's classification) and by the db package (to seed
// the "topics" table), so the two never drift apart.
package topics

import "strings"

// Topics is the list of news types. An article can have several of them
// (at most MaxPerArticle), the first being its main one.
var Topics = []string{
	"Politique",
	"Économie",
	"International",
	"Société",
	"Santé",
	"Sciences & Tech",
	"Environnement",
	"Sport",
	"Faits divers",
	"Insolite",
	"Divertissement",
	"Gaming",
	"Cinéma",
	"Télévision",
	"People",
}

// MaxPerArticle is how many types one article can have.
const MaxPerArticle = 3

// Version identifies this taxonomy. Articles analyzed under an older
// version are analyzed again by the next aggregation, so they get types
// that did not exist back then. Bump it whenever Topics changes.
//
// Version 1: one topic per article, 10 topics (including "Culture").
// Version 2: up to 3 types per article, 15 types.
const Version = 2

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
// query typed without accents ("economie", "cinema") still matches.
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

// Normalize maps the names a model returned to canonical topics: unknown
// names and duplicates are dropped, order is kept, and at most
// MaxPerArticle remain.
func Normalize(names []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, n := range names {
		t, ok := Find(n)
		if !ok || seen[t] {
			continue
		}
		seen[t] = true
		out = append(out, t)
		if len(out) == MaxPerArticle {
			break
		}
	}
	return out
}
