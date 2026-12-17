package rss

import (
	"net/url"
	"regexp"
	"strings"
)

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
