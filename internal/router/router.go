package router

import (
	"net/http"

	"github.com/AuraReaper/dev_signal/internal/handler"
)

func NewRouter(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /collect/hacker-news-articles", h.CreateArticle)
	mux.HandleFunc("GET /articles/latest", h.GetLatestArticle)
	mux.HandleFunc("POST /collect/github-releases", h.CreateReleaseNotes)

	return mux
}
