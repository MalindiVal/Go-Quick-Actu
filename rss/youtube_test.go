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

	if len(feed.Items) != 1 {
		t.Fatalf("nombre d'articles = %d, attendu 1", len(feed.Items))
	}

	a := MapToArticle(feed.Items[0], "Le Monde (vidéo)")

	tests := []struct {
		name string
		got  string
		want string
	}{
		{
			name: "link",
			got:  a.Link,
			want: "https://www.youtube.com/watch?v=abcdefghijk",
		},
		{
			name: "title",
			got:  a.Title,
			want: "Pourquoi le prix de l'électricité baisse",
		},
		{
			name: "description",
			got:  a.Description,
			want: "Les tarifs réglementés baissent en février. Abonnez-vous : https://example.com",
		},
		{
			name: "image",
			got:  a.Image,
			want: "https://i2.ytimg.com/vi/abcdefghijk/hqdefault.jpg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}
