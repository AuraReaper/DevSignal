package handler

import (
	"log"
	"net/http"
	"strings"
)

func (h *Handler) CreateReleaseNotes(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	owner := strings.TrimSpace(q.Get("owner"))
	repo := strings.TrimSpace(q.Get("repo"))
	if owner == "" || repo == "" {
		http.Error(w, "owner and repo query parameters are required", http.StatusBadRequest)
		return
	}

	err := h.svc.GenerateReleaseNotes(owner, repo)
	if err != nil {
		log.Printf("unable to fetch release notes for %s/%s: %v", owner, repo, err)
		http.Error(w, "unable to fetch release notes", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
}
