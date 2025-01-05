// API handlers
// internal/api/handlers/graph.go

package handlers

import (
    "net/http"
    "encoding/json"
)

type GraphHandler struct {
    processor *graph.Processor
    cache     *store.Cache
}

func (h *GraphHandler) GetEnrichedGraph(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    // Try to get from cache first
    if cached, ok := h.cache.Get("enriched_graph"); ok {
        json.NewEncoder(w).Encode(cached)
        return
    }

    // Process new graph data
    graphData, err := h.processor.ProcessGraphData(ctx, nil)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Cache the result
    h.cache.Set("enriched_graph", graphData)

    json.NewEncoder(w).Encode(graphData)
}