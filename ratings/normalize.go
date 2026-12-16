package ratings

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// sameTitle tells whether a database's title is the one looked for: equal
// once case, accents, punctuation and trademark signs are ignored. It is
// strict on purpose: "Dune" must not get the scores of "Dune: Part Two".
func sameTitle(found, wanted string) bool {
	return Fold(found) != "" && Fold(found) == Fold(wanted)
}

// Fold lowers case, removes accents, trademark signs and punctuation, and
// keeps single spaces.
func Fold(s string) string {
	var b strings.Builder
	space := false
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		case r == '™' || r == '®' || r == '\'' || r == '’':
		default:
			space = true
		}
	}
	return b.String()
}

// slug turns a title into the URL form sites use ("elden-ring").
func slug(s string) string { return strings.ReplaceAll(Fold(s), " ", "-") }
