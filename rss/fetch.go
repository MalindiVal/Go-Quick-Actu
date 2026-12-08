package rss

import (
	"html"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"goquickactu/models"

	"github.com/mmcdole/gofeed"
	ext "github.com/mmcdole/gofeed/extensions"
)

var (
	htmlTags   = regexp.MustCompile(`(?s)<[^>]*>`)
	whitespace = regexp.MustCompile(`\s+`)
)

// maxTitleRunes bounds the title built from a post's text, for sources
// such as Mastodon whose items have no title of their own.
const maxTitleRunes = 120

// maxMediaDescriptionRunes bounds a video's description.
const maxMediaDescriptionRunes = 600

// CleanText turns an HTML fragment (feed descriptions often carry markup,
// social posts always do) into plain text on a single line.
func CleanText(s string) string {
	s = htmlTags.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	return strings.TrimSpace(whitespace.ReplaceAllString(s, " "))
}

func MapToArticle(item *gofeed.Item, source string) models.Article {
	published := time.Now()
	if item.PublishedParsed != nil {
		published = *item.PublishedParsed
	} else if item.UpdatedParsed != nil {
		published = *item.UpdatedParsed
	}

	description := CleanText(item.Description)
	if description == "" {
		description = CleanText(item.Content)
	}
	if description == "" {
		// YouTube puts a video's description in media:group/media:description.
		// It often ends with links and promotion: only its start is kept.
		description = truncate(CleanText(mediaDescription(item.Extensions)), maxMediaDescriptionRunes)
	}

	title := CleanText(item.Title)
	if title == "" {
		title = truncate(description, maxTitleRunes)
	}

	return models.Article{
		Title:       title,
		Link:        item.Link,
		Description: description,
		Source:      source,
		PublishedAt: published,
		Image:       ItemImage(item),
	}
}

// mediaDescription returns the Media RSS description of an item, at the
// top level or inside media:group, or "".
func mediaDescription(exts ext.Extensions) string {
	media := exts["media"]
	if media == nil {
		return ""
	}
	for _, d := range media["description"] {
		if strings.TrimSpace(d.Value) != "" {
			return d.Value
		}
	}
	for _, g := range media["group"] {
		for _, d := range g.Children["description"] {
			if strings.TrimSpace(d.Value) != "" {
				return d.Value
			}
		}
	}
	return ""
}

func truncate(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:max])) + "…"
}
