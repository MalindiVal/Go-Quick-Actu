package ia

import (
	"regexp"
	"strings"

	"goquickactu/models"
)

// fullDate is a week day followed by a day and a month.
var fullDate = regexp.MustCompile(`(?i)\b(lundi|mardi|mercredi|jeudi|vendredi|samedi|dimanche) (\d{1,2}(?:er)? (?:janvier|février|mars|avril|mai|juin|juillet|août|septembre|octobre|novembre|décembre))`)

// dateChecker returns a function that drops the dates the model made up:
// when an article only says "samedi", a small model completes it, often
// wrongly, whatever the prompt says. A date no article gives is cut down
// to its week day.
func dateChecker(articles []models.Article) func(string) string {
	var b strings.Builder
	for _, a := range articles {
		b.WriteString(strings.ToLower(a.Title + "\n" + a.Description + "\n"))
	}
	known := b.String()
	return func(text string) string {
		return fullDate.ReplaceAllStringFunc(text, func(match string) string {
			m := fullDate.FindStringSubmatch(match)
			if strings.Contains(known, strings.ToLower(m[2])) {
				return match
			}
			return m[1]
		})
	}
}
