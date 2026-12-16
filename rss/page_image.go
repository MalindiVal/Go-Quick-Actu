package rss

import (
	"context"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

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
