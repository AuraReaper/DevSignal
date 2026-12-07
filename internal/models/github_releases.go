package models

type GithubReleaseNotes struct {
	Name string `json:"name"`
	Body string `json:"body"`
}

type GithubReleasesMetadata struct {
	ID          int    `json:"id"`
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	Body        string `json:"body"`
	HTMLURL     string `json:"html_url"`
	PublishedAt string `json:"published_at"`
}
