// internal/core/github/sync.go
package github

import (
    "context"
    "fmt"
    "log"
    "sync"
    "time"

    "github.com/cdaprod/sanity-backend-dev/internal/models"
    "github.com/cdaprod/sanity-backend-dev/internal/store"
)

type SyncOptions struct {
    IncludeTopics       bool
    IncludeContributors bool
    BatchSize           int
    Concurrency        int
}

type Syncer struct {
    client     *Client
    store      store.Store
    cache      *store.Cache
    options    SyncOptions
    syncMutex  sync.Mutex
    lastSync   time.Time
}

func NewSyncer(client *Client, store store.Store, cache *store.Cache, options SyncOptions) *Syncer {
    if options.BatchSize == 0 {
        options.BatchSize = 50
    }
    if options.Concurrency == 0 {
        options.Concurrency = 5
    }

    return &Syncer{
        client:  client,
        store:   store,
        cache:   cache,
        options: options,
    }
}

func (s *Syncer) SyncRepositories(ctx context.Context) error {
    s.syncMutex.Lock()
    defer s.syncMutex.Unlock()

    log.Printf("Starting repository sync at %v", time.Now().UTC())

    // Fetch all repositories
    repos, err := s.client.FetchRepositories(ctx)
    if err != nil {
        return fmt.Errorf("failed to fetch repositories: %w", err)
    }

    // Process repositories in batches with goroutines
    var wg sync.WaitGroup
    sem := make(chan struct{}, s.options.Concurrency)
    errChan := make(chan error, len(repos))

    for i := 0; i < len(repos); i += s.options.BatchSize {
        end := i + s.options.BatchSize
        if end > len(repos) {
            end = len(repos)
        }

        batch := repos[i:end]
        wg.Add(1)
        sem <- struct{}{} // Acquire semaphore

        go func(batch []*models.Repository) {
            defer wg.Done()
            defer func() { <-sem }() // Release semaphore

            if err := s.processBatch(ctx, batch); err != nil {
                errChan <- err
                return
            }
        }(batch)
    }

    // Wait for all goroutines to complete
    wg.Wait()
    close(errChan)

    // Check for any errors
    for err := range errChan {
        if err != nil {
            return fmt.Errorf("batch processing error: %w", err)
        }
    }

    // Update sync metadata
    s.lastSync = time.Now().UTC()
    s.cache.Set("last_sync", s.lastSync)
    
    log.Printf("Repository sync completed at %v", s.lastSync)
    return nil
}

func (s *Syncer) processBatch(ctx context.Context, repos []*models.Repository) error {
    for _, repo := range repos {
        // Enrich repository with additional data if needed
        if s.options.IncludeTopics {
            topics, err := s.client.GetRepositoryTopics(ctx, s.client.username, repo.Name)
            if err != nil {
                log.Printf("Warning: failed to fetch topics for %s: %v", repo.Name, err)
            } else {
                repo.Topics = topics
            }
        }

        if s.options.IncludeContributors {
            contributors, err := s.client.GetRepositoryContributors(ctx, s.client.username, repo.Name)
            if err != nil {
                log.Printf("Warning: failed to fetch contributors for %s: %v", repo.Name, err)
            } else {
                // Store contributors in repository metadata or process as needed
                _ = contributors
            }
        }

        // Store repository
        if err := s.store.SaveRepository(ctx, repo); err != nil {
            return fmt.Errorf("failed to save repository %s: %w", repo.Name, err)
        }
    }

    return nil
}

func (s *Syncer) GetSyncStatus() (time.Time, bool) {
    if lastSync, ok := s.cache.Get("last_sync"); ok {
        if t, ok := lastSync.(time.Time); ok {
            return t, true
        }
    }
    return time.Time{}, false
}

// Helper function to check if sync is needed
func (s *Syncer) SyncNeeded() bool {
    lastSync, ok := s.GetSyncStatus()
    if !ok {
        return true
    }

    // Check if enough time has passed since last sync (e.g., 1 hour)
    return time.Since(lastSync) > time.Hour
}

// StartPeriodicSync starts a background goroutine that periodically syncs repositories
func (s *Syncer) StartPeriodicSync(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    go func() {
        for {
            select {
            case <-ctx.Done():
                ticker.Stop()
                return
            case <-ticker.C:
                if s.SyncNeeded() {
                    if err := s.SyncRepositories(ctx); err != nil {
                        log.Printf("Periodic sync failed: %v", err)
                    }
                }
            }
        }
    }()
}