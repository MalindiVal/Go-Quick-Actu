package rss

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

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

var imageExt = regexp.MustCompile(`(?i)\.(jpe?g|png|webp|gif|avif)(\?|$)`)

func looksLikeImage(u string) bool { return imageExt.MatchString(u) }

// absoluteURL resolves ref against base and keeps only http(s) URLs: an
// image URL ends up in an <img src>, so no javascript: or data: URL.
func absoluteURL(ref, base string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return ""
	}
	u, err := url.Parse(ref)
	if err != nil {
		return ""
	}
	if b, err := url.Parse(base); err == nil && !u.IsAbs() {
		u = b.ResolveReference(u)
	}
	if u.Scheme == "" && u.Host != "" { // "//cdn.example/a.jpg" without base
		u.Scheme = "https"
	}
	if u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		return ""
	}
	return u.String()
}

// pageHeadLimit is how much of an article page is read to find its share
// image: the <meta> tags are in the <head>.
const pageHeadLimit = 512 << 10

var (
	pageClient = &http.Client{Timeout: 10 * time.Second}
	metaTag    = regexp.MustCompile(`(?is)<meta\s[^>]*>`)
	attrRe     = regexp.MustCompile(`(?is)([a-z:_-]+)\s*=\s*("([^"]*)"|'([^']*)')`)
)

// PageImage fetches an article page and returns its share image
// (og:image, else twitter:image), or "" when there is none or the page
// cannot be read. It is the fallback for feeds that carry no image.
func PageImage(ctx context.Context, link string) string {
	if absoluteURL(link, "") == "" {
		return ""
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/html")
	res, err := pageClient.Do(req)
	if err != nil {
		return ""
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Content-Type"), "html") {
		return ""
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, pageHeadLimit))
	if err != nil && len(body) == 0 {
		return ""
	}
	return shareImage(string(body), res.Request.URL.String())
}

func shareImage(page, base string) string {
	found := map[string]string{}
	for _, tag := range metaTag.FindAllString(page, -1) {
		attrs := map[string]string{}
		for _, m := range attrRe.FindAllStringSubmatch(tag, -1) {
			attrs[strings.ToLower(m[1])] = html.UnescapeString(m[3] + m[4])
		}
		key := strings.ToLower(attrs["property"])
		if key == "" {
			key = strings.ToLower(attrs["name"])
		}
		if _, seen := found[key]; !seen && attrs["content"] != "" {
			found[key] = attrs["content"]
		}
	}
	for _, key := range []string{"og:image:secure_url", "og:image", "og:image:url", "twitter:image", "twitter:image:src"} {
		if u := absoluteURL(found[key], base); u != "" {
			return u
		}
	}
	return ""
}
