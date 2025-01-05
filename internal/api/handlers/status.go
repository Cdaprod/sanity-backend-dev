// internal/api/handlers/status.go

type StatusHandler struct {
    cache *store.Cache
}

func NewStatusHandler(cache *store.Cache) *StatusHandler {
    return &StatusHandler{cache: cache}
}

func (h *StatusHandler) GetSyncStatus(w http.ResponseWriter, r *http.Request) {
    lastSync, ok := h.cache.Get("last_sync")
    if !ok {
        lastSync = "never"
    }

    json.NewEncoder(w).Encode(map[string]interface{}{
        "lastSync": lastSync,
        "status":   "operational",
    })
}