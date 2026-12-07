package models

import "time"

type Article struct {
	ID           string
	SourceType   string // eg:- github, hacker-news
	SourceKey    string // repo, field or collection eg:-vercel/next.js, top-stories etc
	ExternalID   string
	CanonicalURL string // link to that item
	Title        string
	PublishedAt  *time.Time
	FetchedAt    time.Time
	Story        any
}
