package rss

import (
	"testing"

	"github.com/mmcdole/gofeed"
)

// Extrait d'un vrai flux de chaîne YouTube (Atom + Media RSS).
const youtubeFeed = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/" xmlns="http://www.w3.org/2005/Atom">
 <title>Le Monde</title>
 <entry>
  <id>yt:video:abcdefghijk</id>
  <yt:videoId>abcdefghijk</yt:videoId>
  <title>Pourquoi le prix de l&#39;électricité baisse</title>
  <link rel="alternate" href="https://www.youtube.com/watch?v=abcdefghijk"/>
  <published>2026-12-08T08:00:47+00:00</published>
  <media:group>
   <media:title>Pourquoi le prix de l&#39;électricité baisse</media:title>
   <media:content url="https://www.youtube.com/v/abcdefghijk?version=3" type="application/x-shockwave-flash" width="640" height="390"/>
   <media:thumbnail url="https://i2.ytimg.com/vi/abcdefghijk/hqdefault.jpg" width="480" height="360"/>
   <media:description>Les tarifs réglementés baissent en février.
Abonnez-vous : https://example.com</media:description>
  </media:group>
 </entry>
</feed>`

func TestYouTubeItem(t *testing.T) {
	feed, err := gofeed.NewParser().ParseString(youtubeFeed)
	if err != nil {
		t.Fatal(err)
	}
	a := MapToArticle(feed.Items[0], "Le Monde (vidéo)")
	if a.Link != "https://www.youtube.com/watch?v=abcdefghijk" {
		t.Errorf("link = %q", a.Link)
	}
	if a.Title != "Pourquoi le prix de l'électricité baisse" {
		t.Errorf("title = %q", a.Title)
	}
	if a.Description != "Les tarifs réglementés baissent en février. Abonnez-vous : https://example.com" {
		t.Errorf("description = %q", a.Description)
	}
	if a.Image != "https://i2.ytimg.com/vi/abcdefghijk/hqdefault.jpg" {
		t.Errorf("image = %q", a.Image)
	}
}
