package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/AuraReaper/dev_signal/internal/models"
)

const githubReleaseBaseURL = "https://api.github.com"

func (s *Service) GenerateReleaseNotes(owner, repo string) error {
	metadata, err := getLatestRelease(owner, repo)
	if err != nil {
		return err
	}

	releaseNotes := &models.GithubReleaseNotes{
		Name: metadata.Name,
		Body: metadata.Body,
	}
	return s.saveReleaseNotes(releaseNotes, metadata)
}

func (s *Service) saveReleaseNotes(notes *models.GithubReleaseNotes, metadata *models.GithubReleasesMetadata) error {
	publishedAt, err := time.Parse(time.RFC3339, metadata.PublishedAt)
	if err != nil {
		return err
	}

	artilce := models.Article{
		ID:           uuid.New().String(),
		SourceType:   "github-releases",
		SourceKey:    metadata.TagName,
		ExternalID:   strconv.Itoa(metadata.ID),
		CanonicalURL: metadata.HTMLURL,
		Title:        metadata.Name,
		PublishedAt:  &publishedAt,
		FetchedAt:    time.Now(),
		Story:        notes,
	}

	if err := s.repo.AddReleaseNotes(&artilce); err != nil {
		return err
	}

	return nil
}

func getLatestRelease(owner, repo string) (*models.GithubReleasesMetadata, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/releases/latest", githubReleaseBaseURL, owner, repo)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("github returned status %s: %s", resp.Status, string(body))
	}

	var metadata models.GithubReleasesMetadata
	if err := json.NewDecoder(resp.Body).Decode(&metadata); err != nil {
		return nil, fmt.Errorf("error decoding Github Release Notes %w", err)
	}

	return &metadata, nil
}
