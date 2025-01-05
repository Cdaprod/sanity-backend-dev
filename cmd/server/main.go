// cmd/server/main.go
package main

import (
    "context"
    "fmt"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    "github.com/cdaprod/sanity-backend-dev/internal/api/routes"
    "github.com/cdaprod/sanity-backend-dev/internal/config"
    "github.com/cdaprod/sanity-backend-dev/internal/core/github"
    "github.com/cdaprod/sanity-backend-dev/internal/core/graph"
    "github.com/cdaprod/sanity-backend-dev/internal/store"
    "github.com/cdaprod/sanity-backend-dev/pkg/httputil"
    "github.com/go-chi/chi/v5"
    "github.com/go-chi/chi/v5/middleware"
    "github.com/go-chi/cors"
)

func main() {
    if err := run(); err != nil {
        log.Fatal(err)
    }
}

func run() error {
    // Initialize context with cancellation
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()

    // Load configuration
    cfg, err := config.Load()
    if err != nil {
        return fmt.Errorf("failed to load config: %w", err)
    }

    // Initialize components
    cache := store.NewCache(time.Duration(cfg.CacheExpiration) * time.Second)
    store := store.NewStore()
    ghClient := github.NewClient(cfg.GithubToken, cfg.GithubUsername)
    ghSyncer := github.NewSyncer(ghClient, store, cache, github.SyncOptions{
        BatchSize:    50,
        Concurrency: 5,
    })
    graphProcessor := graph.NewProcessor(store)

    // Setup router with middleware
    router := setupRouter(cfg)

    // Setup API routes
    routes.SetupRoutes(router, ghSyncer, graphProcessor, cache)

    // Start background sync
    go runBackgroundSync(ctx, ghSyncer, cfg.SyncInterval)

    // Start initial sync
    if err := ghSyncer.SyncRepositories(ctx); err != nil {
        log.Printf("Initial sync failed: %v", err)
    }

    // Create server
    srv := &http.Server{
        Addr:         ":" + cfg.Port,
        Handler:      router,
        ReadTimeout:  15 * time.Second,
        WriteTimeout: 15 * time.Second,
        IdleTimeout:  60 * time.Second,
    }

    // Start server in a goroutine
    go func() {
        log.Printf("Server starting on port %s", cfg.Port)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Printf("Server error: %v", err)
            cancel()
        }
    }()

    // Wait for interrupt signal
    return handleShutdown(ctx, srv)
}

func setupRouter(cfg *config.Config) *chi.Mux {
    r := chi.NewRouter()

    // Basic middleware
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.RealIP)
    r.Use(middleware.RequestID)
    r.Use(middleware.Timeout(30 * time.Second))

    // CORS middleware
    r.Use(cors.Handler(cors.Options{
        AllowedOrigins:   cfg.CORSAllowedOrigins,
        AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
        AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
        ExposedHeaders:   []string{"Link"},
        AllowCredentials: true,
        MaxAge:           300,
    }))

    // Add custom middleware
    r.Use(httputil.RequestID())
    r.Use(httputil.Timeout(30 * time.Second))

    return r
}

func runBackgroundSync(ctx context.Context, syncer *github.Syncer, interval int) {
    ticker := time.NewTicker(time.Duration(interval) * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            if err := syncer.SyncRepositories(ctx); err != nil {
                log.Printf("Background sync failed: %v", err)
            }
        }
    }
}

func handleShutdown(ctx context.Context, srv *http.Server) error {
    // Wait for interrupt signal
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

    // Block until signal is received
    <-sigChan
    log.Println("Shutting down server...")

    // Create shutdown context with timeout
    shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
    defer cancel()

    // Attempt graceful shutdown
    if err := srv.Shutdown(shutdownCtx); err != nil {
        return fmt.Errorf("server shutdown failed: %w", err)
    }

    log.Println("Server gracefully stopped")
    return nil
}