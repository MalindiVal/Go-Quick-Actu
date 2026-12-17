package ratings

import "testing"

func TestSameTitle(t *testing.T) {
	cases := []struct {
		found, wanted string
		want          bool
	}{
		{"ELDEN RING™", "Elden Ring", true},
		{"Le Comte de Monte-Cristo", "le comte de monte cristo", true},
		{"Assassin's Creed Shadows", "Assassins Creed Shadows", true},
		{"Dune: Part Two", "Dune", false},
		{"", "", false},
	}
	for _, c := range cases {
		if got := sameTitle(c.found, c.wanted); got != c.want {
			t.Errorf("sameTitle(%q, %q) = %v, want %v", c.found, c.wanted, got, c.want)
		}
	}
}
