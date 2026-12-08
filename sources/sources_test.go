package sources

import (
	"strings"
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

func TestInvestigativeSourcesAreMedia(t *testing.T) {
	n := 0
	for _, s := range FeedSources {
		if !s.Investigative {
			continue
		}
		n++
		if s.Kind != KindMedia {
			t.Errorf("%s : seule la presse (media) peut être marquée investigation", s.Name)
		}
		if s.Specialty != "" {
			t.Errorf("%s : un média d'investigation n'a pas de spécialité", s.Name)
		}
	}
	if n == 0 {
		t.Error("aucune source d'investigation")
	}
}

func TestVideoSourcesAreYouTubeMedia(t *testing.T) {
	if len(VideoSources()) == 0 {
		t.Fatal("aucune chaîne vidéo")
	}
	for _, s := range FeedSources {
		if !s.Video {
			continue
		}
		if s.Kind != KindMedia || s.Specialty != "" || s.Investigative {
			t.Errorf("%s : une chaîne vidéo est un média généraliste", s.Name)
		}
		if !strings.HasPrefix(s.URL, "https://www.youtube.com/feeds/videos.xml?channel_id=UC") {
			t.Errorf("%s : flux YouTube attendu, pas %q", s.Name, s.URL)
		}
	}
}
