package handler

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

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

func (h *Handler) GetLatestArticle(w http.ResponseWriter, r *http.Request) {
	sourceType := strings.TrimSpace(r.URL.Query().Get("source_type"))
	if sourceType == "" {
		http.Error(w, "source_type query parameter is required", http.StatusBadRequest)
		return
	}

	article, err := h.svc.GetLatestArticle(sourceType)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "no articles found for source type", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "failed to get latest article", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(article); err != nil {
		log.Printf("failed to encode latest article: %v", err)
	}
}
