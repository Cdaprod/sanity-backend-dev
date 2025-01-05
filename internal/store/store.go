// internal/store/store.go
package store

import (
    "context"
    "sync"
    "time"

    "github.com/cdaprod/sanity-backend-dev/internal/models"
)

type Store interface {
    // Repository operations
    SaveRepository(ctx context.Context, repo *models.Repository) error
    GetRepository(ctx context.Context, id string) (*models.Repository, error)
    ListRepositories(ctx context.Context) ([]*models.Repository, error)
    
    // Graph operations
    SaveGraphData(ctx context.Context, data *models.GraphData) error
    GetGraphData(ctx context.Context) (*models.GraphData, error)
    
    // Narrative operations
    SaveNarrativeData(ctx context.Context, data *models.NarrativeData) error
    ListNarrativeData(ctx context.Context) ([]*models.NarrativeData, error)
}

type memoryStore struct {
    mu            sync.RWMutex
    repositories  map[string]*models.Repository
    graphData     *models.GraphData
    narrativeData map[string]*models.NarrativeData
}

func NewStore() Store {
    return &memoryStore{
        repositories:  make(map[string]*models.Repository),
        narrativeData: make(map[string]*models.NarrativeData),
    }
}

// Repository implementations
func (s *memoryStore) SaveRepository(ctx context.Context, repo *models.Repository) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.repositories[repo.ID] = repo
    return nil
}

func (s *memoryStore) GetRepository(ctx context.Context, id string) (*models.Repository, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    if repo, ok := s.repositories[id]; ok {
        return repo, nil
    }
    return nil, ErrNotFound
}

func (s *memoryStore) ListRepositories(ctx context.Context) ([]*models.Repository, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    repos := make([]*models.Repository, 0, len(s.repositories))
    for _, repo := range s.repositories {
        repos = append(repos, repo)
    }
    return repos, nil
}

// Graph implementations
func (s *memoryStore) SaveGraphData(ctx context.Context, data *models.GraphData) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.graphData = data
    return nil
}

func (s *memoryStore) GetGraphData(ctx context.Context) (*models.GraphData, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    if s.graphData == nil {
        return nil, ErrNotFound
    }
    return s.graphData, nil
}

// Narrative implementations
func (s *memoryStore) SaveNarrativeData(ctx context.Context, data *models.NarrativeData) error {
    s.mu.Lock()
    defer s.mu.Unlock()
    s.narrativeData[data.ID] = data
    return nil
}

func (s *memoryStore) ListNarrativeData(ctx context.Context) ([]*models.NarrativeData, error) {
    s.mu.RLock()
    defer s.mu.RUnlock()
    
    narratives := make([]*models.NarrativeData, 0, len(s.narrativeData))
    for _, narrative := range s.narrativeData {
        narratives = append(narratives, narrative)
    }
    return narratives, nil
}

// internal/store/cache.go
package store

import (
    "sync"
    "time"
)

type CacheItem struct {
    Value      interface{}
    Expiration int64
}

type Cache struct {
    mu       sync.RWMutex
    items    map[string]CacheItem
    duration time.Duration
}

func NewCache(duration time.Duration) *Cache {
    cache := &Cache{
        items:    make(map[string]CacheItem),
        duration: duration,
    }
    
    // Start cleanup routine
    go cache.startCleanup()
    
    return cache
}

func (c *Cache) Set(key string, value interface{}) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    c.items[key] = CacheItem{
        Value:      value,
        Expiration: time.Now().Add(c.duration).UnixNano(),
    }
}

func (c *Cache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    item, found := c.items[key]
    if !found {
        return nil, false
    }
    
    if time.Now().UnixNano() > item.Expiration {
        return nil, false
    }
    
    return item.Value, true
}

func (c *Cache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.items, key)
}

func (c *Cache) Clear() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.items = make(map[string]CacheItem)
}

func (c *Cache) startCleanup() {
    ticker := time.NewTicker(c.duration)
    go func() {
        for range ticker.C {
            c.mu.Lock()
            for key, item := range c.items {
                if time.Now().UnixNano() > item.Expiration {
                    delete(c.items, key)
                }
            }
            c.mu.Unlock()
        }
    }()
}