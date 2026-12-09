package models

import (
	"time"

	"goquickactu/ratings"
)

type Article struct {
	Title            string    `json:"title"`
	Link             string    `json:"link"`
	Description      string    `json:"description"`
	Source           string    `json:"source"`
	SourceType       string    `json:"source_type,omitempty"`
	PublishedAt      time.Time `json:"published_at"`
	Keywords         []string  `json:"keywords"`
	PoliticalLeaning string    `json:"political_leaning,omitempty"`
	Topics           []string  `json:"topics"`
	// Countries are the ISO 3166-1 codes of the countries the article is
	// about, main first; empty when none in particular, or when it was
	// analyzed before countries were.
	Countries []string `json:"countries"`
	// Image is the URL of the article's illustration, "" if none.
	Image string `json:"image,omitempty"`
	// Work is the film, series or game the article is about, with its
	// scores; nil when there is none or it was not looked up.
	Work *Work `json:"work,omitempty"`
}

// Work is a film, series or video game, with its critics' and audience
// scores (possibly none).
type Work struct {
	Kind    string           `json:"kind"` // "film", "series" or "game"
	Title   string           `json:"title"`
	Year    int              `json:"year,omitempty"`
	Ratings []ratings.Rating `json:"ratings"`
}
