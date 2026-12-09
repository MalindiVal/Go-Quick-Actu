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

func TestEmbeddedFileLoads(t *testing.T) {
	list, err := Parse(embedded)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != len(FeedSources) || len(list) < 50 {
		t.Errorf("%d sources lues", len(list))
	}
}

func TestParseRejects(t *testing.T) {
	cases := map[string]string{
		"vide":            `{"sources": []}`,
		"champ inconnu":   `{"sources": [{"name": "A", "type": "media", "url": "https://a.fr/rss", "politcal_leaning": "x"}]}`,
		"sans nom":        `{"sources": [{"type": "media", "url": "https://a.fr/rss"}]}`,
		"type inconnu":    `{"sources": [{"name": "A", "type": "blog", "url": "https://a.fr/rss"}]}`,
		"url invalide":    `{"sources": [{"name": "A", "type": "media", "url": "ftp://a.fr/rss"}]}`,
		"nom en double":   `{"sources": [{"name": "A", "type": "media", "url": "https://a.fr/1"}, {"name": "A", "type": "media", "url": "https://a.fr/2"}]}`,
		"flux en double":  `{"sources": [{"name": "A", "type": "media", "url": "https://a.fr/1"}, {"name": "B", "type": "media", "url": "https://a.fr/1"}]}`,
		"spécialité":      `{"sources": [{"name": "A", "type": "media", "url": "https://a.fr/1", "specialty": "Tricot"}]}`,
		"vidéo non média": `{"sources": [{"name": "A", "type": "social", "url": "https://a.fr/1", "video": true}]}`,
	}
	for name, data := range cases {
		if _, err := Parse([]byte(data)); err == nil {
			t.Errorf("%s : accepté", name)
		}
	}
	ok := `{"sources": [{"name": "A", "type": "media", "url": "https://a.fr/1", "political_leaning": "Centre", "video": true}]}`
	list, err := Parse([]byte(ok))
	if err != nil || len(list) != 1 || list[0].URL != "https://a.fr/1" || !list[0].Video {
		t.Errorf("source valide : %+v, %v", list, err)
	}
}

func TestFactCheckSources(t *testing.T) {
	if len(FactCheckSources()) == 0 {
		t.Fatal("aucune source de fact-checking")
	}
	if _, err := Parse([]byte(`{"sources": [{"name": "A", "type": "party", "url": "https://a.fr/1", "factcheck": true}]}`)); err == nil {
		t.Error("factcheck accepté hors du type media")
	}
}

func TestDefaultSite(t *testing.T) {
	for feed, want := range map[string]string{
		"https://www.lemonde.fr/rss/une.xml":                        "https://www.lemonde.fr/",
		"https://www.youtube.com/feeds/videos.xml?channel_id=UCabc": "https://www.youtube.com/channel/UCabc",
		"http://reporterre.net/spip.php?page=backend":               "http://reporterre.net/",
	} {
		if got := DefaultSite(feed); got != want {
			t.Errorf("DefaultSite(%q) = %q, want %q", feed, got, want)
		}
	}
}

func TestEverySourceHasASite(t *testing.T) {
	for _, s := range FeedSources {
		if s.Site == "" {
			t.Errorf("%s : pas de site", s.Name)
		}
	}
}
