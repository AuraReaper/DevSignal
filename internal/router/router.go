package router

import (
	"net/http"

	"github.com/AuraReaper/dev_signal/internal/handler"
)

func NewRouter(h *handler.Handler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /collect/hackernews", h.CreateArticle)
	mux.HandleFunc("GET /articles/hackernews", h.GetLatestArticle)

	return mux
}
