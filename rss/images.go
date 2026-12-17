package rss

import (
	"html"
	"regexp"
	"strings"

	"github.com/mmcdole/gofeed"
	ext "github.com/mmcdole/gofeed/extensions"
)

// ItemImage returns the illustration a feed gives for an item, or "":
// the item's image, an image enclosure, a Media RSS content or thumbnail,
// or else the first <img> of its HTML description or content.
func ItemImage(item *gofeed.Item) string {
	if item.Image != nil {
		if u := absoluteURL(item.Image.URL, item.Link); u != "" {
			return u
		}
	}
	for _, e := range item.Enclosures {
		if strings.HasPrefix(e.Type, "image/") || (e.Type == "" && looksLikeImage(e.URL)) {
			if u := absoluteURL(e.URL, item.Link); u != "" {
				return u
			}
		}
	}
	if u := mediaImage(item.Extensions, item.Link); u != "" {
		return u
	}
	for _, s := range []string{item.Content, item.Description} {
		if m := imgTag.FindStringSubmatch(s); m != nil {
			if u := absoluteURL(html.UnescapeString(m[1]), item.Link); u != "" {
				return u
			}
		}
	}
	return ""
}

var imgTag = regexp.MustCompile(`(?is)<img[^>]+src\s*=\s*["']([^"']+)["']`)

// mediaImage reads Media RSS (media:content, media:thumbnail, possibly
// inside media:group), the most common way news feeds attach a picture.
func mediaImage(exts ext.Extensions, base string) string {
	media := exts["media"]
	if media == nil {
		return ""
	}
	var walk func(list []ext.Extension) string
	walk = func(list []ext.Extension) string {
		for _, e := range list {
			medium, typ := e.Attrs["medium"], e.Attrs["type"]
			isImage := medium == "image" || strings.HasPrefix(typ, "image/") ||
				(medium == "" && typ == "" && looksLikeImage(e.Attrs["url"]))
			if e.Name == "thumbnail" || (e.Name == "content" && isImage) {
				if u := absoluteURL(e.Attrs["url"], base); u != "" {
					return u
				}
			}
			for _, children := range e.Children {
				if u := walk(children); u != "" {
					return u
				}
			}
		}
		return ""
	}
	for _, name := range []string{"content", "thumbnail", "group"} {
		if u := walk(media[name]); u != "" {
			return u
		}
	}
	return ""
}
