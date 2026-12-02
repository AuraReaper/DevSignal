package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
	"uuid"

	"github.com/AuraReaper/dev_signal/internal/models"
	"github.com/AuraReaper/dev_signal/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		svc: svc,
	}
}

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	stories, err := service.FetchTopStories()
	if err != nil {
		log.Printf("failed to fetch Hacker News stories: %v", err)
		http.Error(w, "failed to fetch stories", http.StatusInternalServerError)
		return
	}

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
			CanonicalURL: "https://ycombinator.com",
			Title:        story.Title,
			PublishedAt:  publishedAt,
			FetchedAt:    time.Now(),
			Story:        story,
		}

		if err = h.svc.CreateArticle(article); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		collected++
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]int{"collected": len(stories)}); err != nil {
		log.Printf("failed to encode collection result: %v", err)
	}
}

func (h *Handler) GetLatestArticle(w http.ResponseWriter, r *http.Request) {
	article, err := h.svc.GetLatestArticle()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(article); err != nil {
		http.Error(w, "Failed to encode article", http.StatusInternalServerError)
		return
	}
}
