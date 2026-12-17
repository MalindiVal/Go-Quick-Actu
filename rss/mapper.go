package rss

import (
	"time"

	"goquickactu/models"

	"github.com/mmcdole/gofeed"
)

const (
	// maxTitleRunes bounds the title built from a post's text, for sources
	// such as Mastodon whose items have no title of their own.
	maxTitleRunes = 120

	// maxMediaDescriptionRunes bounds a video's description.
	maxMediaDescriptionRunes = 600
)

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
		description = truncate(
			CleanText(mediaDescription(item.Extensions)),
			maxMediaDescriptionRunes,
		)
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
