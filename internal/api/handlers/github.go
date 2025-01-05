// internal/api/handlers/github.go

package handlers

import (
    "encoding/json"
    "net/http"
    "time"

    "github.com/cdaprod/sanity-backend-dev/internal/core/github"
)

type GitHubHandler struct {
    syncer *github.Syncer
}

func NewGitHubHandler(syncer *github.Syncer) *GitHubHandler {
    return &GitHubHandler{syncer: syncer}
}

func (h *GitHubHandler) GetRepositories(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    repos, err := h.syncer.GetRepositories(ctx)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    json.NewEncoder(w).Encode(repos)
}

func (h *GitHubHandler) TriggerSync(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    if err := h.syncer.SyncRepositories(ctx); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.WriteHeader(http.StatusOK)
    json.NewEncoder(w).Encode(map[string]string{
        "status": "sync completed",
        "time":   time.Now().UTC().Format(time.RFC3339),
    })
}