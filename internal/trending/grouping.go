package trending

import (
	"time"
)

type group struct {
	forms    map[string]int // spelling -> uses, to display the usual one
	articles map[int]bool
	sources  map[string]string // source -> type
	topics   map[string]int
	latest   time.Time
}

// jaccard is the number of articles a and b share over the number of
// articles either has.
func jaccard(a, b map[int]bool) float64 {
	n := 0
	for id := range a {
		if b[id] {
			n++
		}
	}
	union := len(a) + len(b) - n
	if union == 0 {
		return 0
	}
	return float64(n) / float64(union)
}

func usualForm(forms map[string]int) string {
	best, bestN := "", -1
	for f, n := range forms {
		if n > bestN || (n == bestN && f < best) {
			best, bestN = f, n
		}
	}
	return best
}
