package trending

import (
	"unicode"
)

func mainTopic(topics map[string]int) string {
	best, bestN := "", 0
	for t, n := range topics {
		if n > bestN || (n == bestN && t < best) {
			best, bestN = t, n
		}
	}
	return best
}

// concentration is the share of the n articles whose main type is the
// most common one.
func concentration(topics map[string]int, n int) float64 {
	if n == 0 {
		return 0
	}
	best := 0
	for _, c := range topics {
		best = max(best, c)
	}
	return float64(best) / float64(n)
}

// isName tells whether a keyword is mostly written capitalized, as proper
// nouns are ("Marine Le Pen", "Loi de finances" but not "budget").
func isName(_ string, forms map[string]int) bool {
	upper, total := 0, 0
	for f, c := range forms {
		total += c
		for _, r := range f {
			if unicode.IsUpper(r) {
				upper += c
			}
			break
		}
	}
	return upper*2 > total
}
