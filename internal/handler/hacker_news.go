package handler

import (
	"log"
	"net/http"

	"github.com/AuraReaper/dev_signal/internal/service"
)

func (h *Handler) CreateArticle(w http.ResponseWriter, r *http.Request) {
	stories, err := service.FetchTopStories()
	if err != nil {
		log.Printf("failed to fetch Hacker News stories: %v", err)
		http.Error(w, "failed to fetch stories", http.StatusInternalServerError)
		return
	}

	if err := h.svc.CreateArticle(stories); err != nil {
		log.Printf("failed to save Hacker News stories: %v", err)
		http.Error(w, "failed to save stories", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	// if err := json.NewEncoder(w).Encode(map[string]int{"collected": len(stories)}); err != nil {
	// 	log.Printf("failed to encode collection result: %v", err)
	// }
}
