package socialtrends

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"goquickactu/internal/trending"
)

// PressIndex is the keywords of recent articles, to tell whether a social
// trend is also covered by the press.
type PressIndex struct {
	entries []pressEntry
}

type pressEntry struct {
	folded   string // fold(keyword), padded with spaces
	words    int
	display  string
	name     bool // usually capitalized: a person, place, organization
	articles map[int]bool
	sources  map[string]bool
}

// NewPressIndex groups the mentions by keyword.
func NewPressIndex(mentions []trending.Mention) *PressIndex {
	byKey := map[string]*pressEntry{}
	upper := map[string]int{}
	total := map[string]int{}
	for _, m := range mentions {
		f := fold(m.Keyword)
		if len([]rune(f)) < 3 {
			continue
		}
		e := byKey[f]
		if e == nil {
			e = &pressEntry{folded: " " + f + " ", words: len(strings.Fields(f)), display: strings.Join(strings.Fields(m.Keyword), " "),
				articles: map[int]bool{}, sources: map[string]bool{}}
			byKey[f] = e
		}
		e.articles[m.ArticleID] = true
		e.sources[m.Source] = true
		total[f]++
		for _, r := range m.Keyword {
			if unicode.IsUpper(r) {
				upper[f]++
				e.display = strings.Join(strings.Fields(m.Keyword), " ")
			}
			break
		}
	}
	idx := &PressIndex{}
	for f, e := range byKey {
		e.name = upper[f]*2 > total[f]
		idx.entries = append(idx.entries, *e)
	}
	return idx
}

// Match returns the press coverage of a trend title, or nil.
//
// A keyword matches when it is the title itself, or appears in it as whole
// words (or the title in it). In a long title, a lone common noun
// ("gouvernement") is too vague to count: only names and keywords of
// several words do. Among matches, the most specific (most words), then
// the most covered, wins.
func (idx *PressIndex) Match(title string) *Coverage {
	t := fold(title)
	if len([]rune(t)) < 3 {
		return nil
	}
	padded := " " + t + " "
	var best *pressEntry
	bestExact := false
	for i := range idx.entries {
		e := &idx.entries[i]
		exact := e.folded == padded
		contained := !exact && strings.Contains(padded, e.folded) && (e.name || e.words > 1)
		contains := !exact && !contained && len([]rune(t)) >= 4 && strings.Contains(e.folded, padded)
		if !exact && !contained && !contains {
			continue
		}
		switch {
		case best == nil,
			exact && !bestExact,
			exact == bestExact && e.words > best.words,
			exact == bestExact && e.words == best.words && len(e.articles) > len(best.articles):
			best, bestExact = e, exact
		}
	}
	if best == nil {
		return nil
	}
	return &Coverage{Keyword: best.display, Articles: len(best.articles), Sources: len(best.sources)}
}

// Annotate sets the press coverage of every item.
func (idx *PressIndex) Annotate(platforms []Platform) {
	for i := range platforms {
		for j := range platforms[i].Items {
			platforms[i].Items[j].Press = idx.Match(platforms[i].Items[j].Title)
		}
	}
}

// fold lowers case, removes accents and keeps only letters and digits
// separated by single spaces, so "Assemblée nationale !" and "assemblee
// nationale" compare equal.
func fold(s string) string {
	var b strings.Builder
	space := false
	for _, r := range norm.NFD.String(strings.ToLower(s)) {
		switch {
		case unicode.Is(unicode.Mn, r):
			continue
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if space && b.Len() > 0 {
				b.WriteRune(' ')
			}
			space = false
			b.WriteRune(r)
		default:
			space = true
		}
	}
	return b.String()
}
