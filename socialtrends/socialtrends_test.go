package socialtrends

import (
	"strings"
	"testing"

	"goquickactu/internal/trending"
)

func TestParseGoogle(t *testing.T) {
	feed := `<?xml version="1.0" encoding="UTF-8"?>
<rss xmlns:ht="https://trends.google.com/trending/rss" version="2.0"><channel>
<item><title>olivier giroud</title><ht:approx_traffic>10000+</ht:approx_traffic><pubDate>Tue, 8 Dec 2026 00:40:00 -0800</pubDate></item>
<item><title>  </title><ht:approx_traffic>200+</ht:approx_traffic></item>
</channel></rss>`
	items, err := parseGoogle(strings.NewReader(feed))
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	it := items[0]
	if it.Title != "olivier giroud" || it.Weight != 10000 || it.Traffic != "10 000+ recherches" || it.PublishedAt.IsZero() {
		t.Errorf("item = %+v", it)
	}
}

func TestParseTraffic(t *testing.T) {
	for in, want := range map[string]int{"200+": 200, "10K+": 10000, "2M+": 2000000, "1,000+": 1000, "": 0} {
		if got := parseTraffic(in); got != want {
			t.Errorf("parseTraffic(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestPressMatch(t *testing.T) {
	m := func(kw string, id int, src string) trending.Mention {
		return trending.Mention{Keyword: kw, ArticleID: id, Source: src}
	}
	idx := NewPressIndex([]trending.Mention{
		m("Olivier Giroud", 1, "A"), m("Olivier Giroud", 2, "B"),
		m("gouvernement", 3, "A"), m("gouvernement", 4, "B"), m("gouvernement", 5, "C"),
		m("Assemblée nationale", 6, "A"),
	})

	cases := map[string]string{
		"olivier giroud": "Olivier Giroud", // exact, accents and case ignored
		"Giroud":         "Olivier Giroud", // title inside a keyword
		"Vote serré à l'assemblee nationale cette nuit": "Assemblée nationale",
		"Le gouvernement annonce une réforme":           "", // lone common noun: too vague
		"gouvernement":                                  "gouvernement",
		"tonnerre":                                      "",
	}
	for title, want := range cases {
		got := idx.Match(title)
		switch {
		case want == "" && got != nil:
			t.Errorf("Match(%q) = %+v, want nil", title, got)
		case want != "" && (got == nil || got.Keyword != want):
			t.Errorf("Match(%q) = %+v, want %q", title, got, want)
		}
	}
	if c := idx.Match("olivier giroud"); c.Articles != 2 || c.Sources != 2 {
		t.Errorf("coverage = %+v, want 2 articles, 2 sources", c)
	}
}
