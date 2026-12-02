package service

import (
	"encoding/json"
	"fmt"
	"net/http"

	models "github.com/AuraReaper/dev_signal/internal/models"
)

const baseURL = "https://hacker-news.firebaseio.com/v0"

func fetchTopStoryIDs() ([]int, error) {
	resp, err := http.Get(baseURL + "/topstories.json")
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
	url := fmt.Sprintf("%s/item/%d.json", baseURL, id)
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
		return nil, fmt.Errorf("decode Hacker News story %d: %w", id, err)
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
