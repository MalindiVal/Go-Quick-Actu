package rss

import (
	"strings"
	"testing"

	"github.com/mmcdole/gofeed"
)

func parseItem(t *testing.T, itemXML string) *gofeed.Item {
	t.Helper()
	feed, err := gofeed.NewParser().ParseString(`<?xml version="1.0"?>
<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel><title>t</title>` + itemXML + `</channel></rss>`)
	if err != nil {
		t.Fatal(err)
	}
	return feed.Items[0]
}

func TestItemImage(t *testing.T) {
	cases := map[string]string{
		"enclosure":       `<item><link>https://ex.fr/a</link><enclosure url="https://img.ex.fr/1.jpg" type="image/jpeg" length="1"/></item>`,
		"media content":   `<item><link>https://ex.fr/a</link><media:content url="https://img.ex.fr/1.jpg" medium="image"/></item>`,
		"media group":     `<item><link>https://ex.fr/a</link><media:group><media:content url="https://img.ex.fr/1.jpg" type="image/jpeg"/></media:group></item>`,
		"thumbnail":       `<item><link>https://ex.fr/a</link><media:thumbnail url="https://img.ex.fr/1.jpg"/></item>`,
		"description img": `<item><link>https://ex.fr/a</link><description><![CDATA[<p><img src="/1.jpg" alt=""/> Texte</p>]]></description></item>`,
	}
	for name, xml := range cases {
		want := "https://img.ex.fr/1.jpg"
		if name == "description img" {
			want = "https://ex.fr/1.jpg"
		}
		if got := ItemImage(parseItem(t, xml)); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}

	audio := `<item><link>https://ex.fr/a</link><enclosure url="https://ex.fr/podcast.mp3" type="audio/mpeg" length="1"/></item>`
	if got := ItemImage(parseItem(t, audio)); got != "" {
		t.Errorf("audio enclosure: got %q, want none", got)
	}
	unsafe := `<item><link>https://ex.fr/a</link><description><![CDATA[<img src="javascript:alert(1)">]]></description></item>`
	if got := ItemImage(parseItem(t, unsafe)); got != "" {
		t.Errorf("javascript URL: got %q, want none", got)
	}
}

func TestShareImage(t *testing.T) {
	page := `<html><head>
<meta name="twitter:image" content="https://ex.fr/tw.jpg">
<meta content="/og.jpg?w=1200&amp;h=630" property="og:image" />
</head>`
	if got := shareImage(page, "https://ex.fr/article"); got != "https://ex.fr/og.jpg?w=1200&h=630" {
		t.Errorf("got %q", got)
	}
	if got := shareImage(strings.Replace(page, "og:image", "og:title", 1), "https://ex.fr/"); got != "https://ex.fr/tw.jpg" {
		t.Errorf("twitter fallback: got %q", got)
	}
}
