// internal/core/sanity/sync.go
package sanity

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
    BatchSize    int
    Concurrency  int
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

// SyncAll syncs all data types to Sanity
func (s *Syncer) SyncAll(ctx context.Context) error {
    s.syncMutex.Lock()
    defer s.syncMutex.Unlock()

    log.Printf("Starting Sanity sync at %v", time.Now().UTC())

    // 1. Sync repositories
    repos, err := s.store.ListRepositories(ctx)
    if err != nil {
        return fmt.Errorf("failed to list repositories: %w", err)
    }

    if err := s.syncRepositories(ctx, repos); err != nil {
        return fmt.Errorf("failed to sync repositories: %w", err)
    }

    // 2. Sync narratives from local store
    narratives, err := s.store.ListNarrativeData(ctx)
    if err != nil {
        return fmt.Errorf("failed to list narratives: %w", err)
    }

    if err := s.syncNarratives(ctx, narratives); err != nil {
        return fmt.Errorf("failed to sync narratives: %w", err)
    }

    // 3. Sync graph metadata
    graphData, err := s.store.GetGraphData(ctx)
    if err != nil {
        return fmt.Errorf("failed to get graph data: %w", err)
    }

    if err := s.client.SyncGraphMetadata(ctx, graphData); err != nil {
        return fmt.Errorf("failed to sync graph metadata: %w", err)
    }

    // Update sync metadata
    s.lastSync = time.Now().UTC()
    s.cache.Set("sanity_last_sync", s.lastSync)
    
    log.Printf("Sanity sync completed at %v", s.lastSync)
    return nil
}

func (s *Syncer) syncRepositories(ctx context.Context, repos []*models.Repository) error {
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

            for _, repo := range batch {
                if err := s.client.SyncRepository(ctx, repo); err != nil {
                    errChan <- fmt.Errorf("failed to sync repository %s: %w", repo.Name, err)
                    return
                }
            }
        }(batch)
    }

    // Wait for all goroutines to complete
    wg.Wait()
    close(errChan)

    // Check for any errors
    for err := range errChan {
        if err != nil {
            return fmt.Errorf("batch sync error: %w", err)
        }
    }

    return nil
}

func (s *Syncer) syncNarratives(ctx context.Context, narratives []*models.NarrativeData) error {
    var wg sync.WaitGroup
    sem := make(chan struct{}, s.options.Concurrency)
    errChan := make(chan error, len(narratives))

    for i := 0; i < len(narratives); i += s.options.BatchSize {
        end := i + s.options.BatchSize
        if end > len(narratives) {
            end = len(narratives)
        }

        batch := narratives[i:end]
        wg.Add(1)
        sem <- struct{}{} // Acquire semaphore

        go func(batch []*models.NarrativeData) {
            defer wg.Done()
            defer func() { <-sem }() // Release semaphore

            for _, narrative := range batch {
                if err := s.client.SyncNarrative(ctx, narrative); err != nil {
                    errChan <- fmt.Errorf("failed to sync narrative %s: %w", narrative.RepoName, err)
                    return
                }
            }
        }(batch)
    }

    // Wait for all goroutines to complete
    wg.Wait()
    close(errChan)

    // Check for any errors
    for err := range errChan {
        if err != nil {
            return fmt.Errorf("batch sync error: %w", err)
        }
    }

    return nil
}

func (s *Syncer) GetSyncStatus() (time.Time, bool) {
    if lastSync, ok := s.cache.Get("sanity_last_sync"); ok {
        if t, ok := lastSync.(time.Time); ok {
            return t, true
        }
    }
    return time.Time{}, false
}

// StartPeriodicSync starts a background goroutine that periodically syncs data to Sanity
func (s *Syncer) StartPeriodicSync(ctx context.Context, interval time.Duration) {
    ticker := time.NewTicker(interval)
    go func() {
        for {
            select {
            case <-ctx.Done():
                ticker.Stop()
                return
            case <-ticker.C:
                if err := s.SyncAll(ctx); err != nil {
                    log.Printf("Periodic Sanity sync failed: %v", err)
                }
            }
        }
    }()
}

// FetchNarratives fetches narratives from Sanity and updates the local store
func (s *Syncer) FetchNarratives(ctx context.Context) error {
    narratives, err := s.client.GetNarratives(ctx)
    if err != nil {
        return fmt.Errorf("failed to fetch narratives from Sanity: %w", err)
    }

    // Store each narrative in local store
    for _, narrative := range narratives {
        if err := s.store.SaveNarrativeData(ctx, narrative); err != nil {
            return fmt.Errorf("failed to save narrative %s: %w", narrative.RepoName, err)
        }
    }

    // Update cache timestamp
    s.cache.Set("narratives_last_fetch", time.Now().UTC())
    
    return nil
}

// RefreshGraphData fetches fresh data and updates Sanity
func (s *Syncer) RefreshGraphData(ctx context.Context) error {
    // Get latest graph data from store
    graphData, err := s.store.GetGraphData(ctx)
    if err != nil {
        return fmt.Errorf("failed to get graph data: %w", err)
    }

    // Update metadata
    graphData.Metadata.GeneratedAt = time.Now().UTC()
    graphData.Metadata.Version = "1.0.0" // Update as needed

    // Sync to Sanity
    if err := s.client.SyncGraphMetadata(ctx, graphData); err != nil {
        return fmt.Errorf("failed to sync updated graph metadata: %w", err)
    }

    return nil
}

// SyncRepositoryWithNarrative syncs a single repository with its narrative data
func (s *Syncer) SyncRepositoryWithNarrative(ctx context.Context, repoName string) error {
    // Get repository
    repos, err := s.store.ListRepositories(ctx)
    if err != nil {
        return fmt.Errorf("failed to list repositories: %w", err)
    }

    var repo *models.Repository
    for _, r := range repos {
        if r.Name == repoName {
            repo = r
            break
        }
    }

    if repo == nil {
        return fmt.Errorf("repository %s not found", repoName)
    }

    // Get narrative
    narratives, err := s.client.GetNarratives(ctx)
    if err != nil {
        return fmt.Errorf("failed to fetch narratives: %w", err)
    }

    var narrative *models.NarrativeData
    for _, n := range narratives {
        if n.RepoName == repoName {
            narrative = n
            break
        }
    }

    // Sync repository
    if err := s.client.SyncRepository(ctx, repo); err != nil {
        return fmt.Errorf("failed to sync repository: %w", err)
    }

    // Sync narrative if exists
    if narrative != nil {
        if err := s.client.SyncNarrative(ctx, narrative); err != nil {
            return fmt.Errorf("failed to sync narrative: %w", err)
        }
    }

    return nil
}

// ValidateSync performs validation of synced data
func (s *Syncer) ValidateSync(ctx context.Context) error {
    // 1. Validate repositories
    repos, err := s.store.ListRepositories(ctx)
    if err != nil {
        return fmt.Errorf("failed to list repositories: %w", err)
    }

    sanityRepos, err := s.client.FetchDocuments(ctx, "repository")
    if err != nil {
        return fmt.Errorf("failed to fetch Sanity repositories: %w", err)
    }

    if len(repos) != len(sanityRepos) {
        return fmt.Errorf("repository count mismatch: store=%d, sanity=%d", 
            len(repos), len(sanityRepos))
    }

    // 2. Validate narratives
    narratives, err := s.store.ListNarrativeData(ctx)
    if err != nil {
        return fmt.Errorf("failed to list narratives: %w", err)
    }

    sanityNarratives, err := s.client.GetNarratives(ctx)
    if err != nil {
        return fmt.Errorf("failed to fetch Sanity narratives: %w", err)
    }

    if len(narratives) != len(sanityNarratives) {
        return fmt.Errorf("narrative count mismatch: store=%d, sanity=%d",
            len(narratives), len(sanityNarratives))
    }

    return nil
}

// GetSyncSummary returns a summary of sync status
func (s *Syncer) GetSyncSummary(ctx context.Context) map[string]interface{} {
    lastSync, ok := s.GetSyncStatus()
    if !ok {
        lastSync = time.Time{}
    }

    repoCount := 0
    if repos, err := s.store.ListRepositories(ctx); err == nil {
        repoCount = len(repos)
    }

    narrativeCount := 0
    if narratives, err := s.store.ListNarrativeData(ctx); err == nil {
        narrativeCount = len(narratives)
    }

    return map[string]interface{}{
        "lastSync":        lastSync,
        "repoCount":      repoCount,
        "narrativeCount": narrativeCount,
        "status":         "operational",
        "version":        "1.0.0",
    }
}