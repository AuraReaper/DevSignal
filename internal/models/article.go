package models

import "time"

type Article struct {
	ID           string
	SourceType   string
	SourceKey    string
	ExternalID   string
	CanonicalURL string
	Title        string
	PublishedAt  *time.Time
	FetchedAt    time.Time
	Story        any
}

type HackerNewsStory struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	By          string `json:"by"`
	URL         string `json:"url"`
	Time        int64  `json:"time"`
	Type        string `json:"type"`
	Score       int    `json:"score"`
	Descendants int    `json:"descendants"`
}
