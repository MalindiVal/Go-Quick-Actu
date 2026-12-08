package sources

import (
	"testing"

	"goquickactu/topics"
)

func TestSourcesAreConsistent(t *testing.T) {
	names := map[string]bool{}
	urls := map[string]bool{}
	for _, s := range FeedSources {
		if names[s.Name] {
			t.Errorf("nom en double : %q", s.Name)
		}
		if urls[s.URL] {
			t.Errorf("flux en double : %q", s.URL)
		}
		names[s.Name], urls[s.URL] = true, true

		if s.Specialty != "" && !topics.IsValid(s.Specialty) {
			t.Errorf("%s : spécialité %q absente de topics.Topics", s.Name, s.Specialty)
		}
		if s.Specialty != "" && s.Kind != KindMedia {
			t.Errorf("%s : seule la presse (media) peut avoir une spécialité", s.Name)
		}
	}
}
