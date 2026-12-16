package rss

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	htmlTags   = regexp.MustCompile(`(?s)<[^>]*>`)
	whitespace = regexp.MustCompile(`\s+`)
)

// CleanText turns an HTML fragment (feed descriptions often carry markup,
// social posts always do) into plain text on a single line.
func CleanText(s string) string {
	s = htmlTags.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(whitespace.ReplaceAllString(s, " "))
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max])) + "…"
}
