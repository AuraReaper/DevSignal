package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"
	"uuid"

	models "github.com/AuraReaper/dev_signal/internal/models"
)

const hackerNewsBaseURL = "https://hacker-news.firebaseio.com/v0"

func fetchTopStoryIDs() ([]int, error) {
	resp, err := http.Get(hackerNewsBaseURL + "/topstories.json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hacker news returned status: %s", resp.Status)
	}

	var storyIDs []int
	if err := json.NewDecoder(resp.Body).Decode(&storyIDs); err != nil {
		return nil, err
	}

	return storyIDs, nil
}

func fetchStory(id int) (*models.HackerNewsStory, error) {
	// https://hacker-news.firebaseio.com/v0/item/8863.json?print=pretty
	url := fmt.Sprintf("%s/item/%d.json", hackerNewsBaseURL, id)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hacker news returned status: %s", resp.Status)
	}

	var story models.HackerNewsStory
	if err := json.NewDecoder(resp.Body).Decode(&story); err != nil {
		return nil, fmt.Errorf("error decoding Hacker News story %d: %w", id, err)
	}

	return &story, nil
}

func FetchTopStories() ([]*models.HackerNewsStory, error) {
	storyIds, err := fetchTopStoryIDs()
	if err != nil {
		return nil, err
	}

	var topStories []*models.HackerNewsStory

	for _, id := range storyIds {
		story, err := fetchStory(id)
		if err != nil {
			return nil, err
		}

		topStories = append(topStories, story)
	}

	return topStories, nil
}

func (s *Service) CreateArticle(stories []*models.HackerNewsStory) error {
	const maxStories = 5
	collected := 0

	for _, story := range stories {
		// test
		if collected >= maxStories {
			break
		}

		var publishedAt *time.Time
		if story.Time > 0 {
			value := time.Unix(story.Time, 0).UTC()
			publishedAt = &value
		}

		article := models.Article{
			ID:           uuid.New().String(),
			SourceType:   "hacker-news",
			SourceKey:    "top-stories",
			ExternalID:   strconv.Itoa(story.ID),
			CanonicalURL: story.URL,
			Title:        story.Title,
			PublishedAt:  publishedAt,
			FetchedAt:    time.Now(),
			Story:        story,
		}

		ok, err := s.repo.AddHackerNewsStory(&article)
		if err != nil {
			return err
		}

		if !ok {
			return errors.New("article already present")
		}
		collected++
	}

	return nil
}

func (s *Service) GetLatestArticle(sourceType string) (*models.Article, error) {
	return s.repo.GetLatestArticle(sourceType)
}
