package models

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
