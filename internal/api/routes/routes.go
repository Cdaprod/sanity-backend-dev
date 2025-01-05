// internal/api/routes/routes.go

package routes

import (
    "github.com/go-chi/chi/v5"
    "github.com/cdaprod/sanity-backend-dev/internal/api/handlers"
    "github.com/cdaprod/sanity-backend-dev/internal/core/github"
    "github.com/cdaprod/sanity-backend-dev/internal/core/graph"
    "github.com/cdaprod/sanity-backend-dev/internal/store"
)

func SetupRoutes(
    r chi.Router,
    ghSyncer *github.Syncer,
    graphProcessor *graph.Processor,
    cache *store.Cache,
) {
    // Health check
    r.Get("/health", handlers.HealthCheck)

    // API routes
    r.Route("/api/v1", func(r chi.Router) {
        // GitHub data endpoints
        r.Route("/github", func(r chi.Router) {
            r.Get("/repos", handlers.NewGitHubHandler(ghSyncer).GetRepositories)
            r.Post("/sync", handlers.NewGitHubHandler(ghSyncer).TriggerSync)
        })

        // Graph data endpoints
        r.Route("/graph", func(r chi.Router) {
            graphHandler := handlers.NewGraphHandler(graphProcessor, cache)
            r.Get("/", graphHandler.GetEnrichedGraph)
            r.Get("/full", graphHandler.GetFullGraph)
            r.Get("/narrative", graphHandler.GetNarrativeGraph)
        })

        // Status endpoints
        r.Route("/status", func(r chi.Router) {
            r.Get("/sync", handlers.NewStatusHandler(cache).GetSyncStatus)
        })
    })
}