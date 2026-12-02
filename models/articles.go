package models

import "time"

type Article struct {
	Title            string    `json:"title"`
	Link             string    `json:"link"`
	Description      string    `json:"description"`
	Source           string    `json:"source"`
	SourceType       string    `json:"source_type,omitempty"`
	PublishedAt      time.Time `json:"published_at"`
	Keywords         []string  `json:"keywords"`
	PoliticalLeaning string    `json:"political_leaning,omitempty"`
	Topic            string    `json:"topic,omitempty"`
}
