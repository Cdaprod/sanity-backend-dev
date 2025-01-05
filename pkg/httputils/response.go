// pkg/httputil/response.go
package httputil

import (
    "encoding/json"
    "net/http"
)

// Response wraps standard API responses
type Response struct {
    Success bool        `json:"success"`
    Data    interface{} `json:"data,omitempty"`
    Error   *ErrorInfo  `json:"error,omitempty"`
    Meta    *MetaInfo   `json:"meta,omitempty"`
}

// ErrorInfo provides detailed error information
type ErrorInfo struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Detail  string `json:"detail,omitempty"`
}

// MetaInfo contains pagination and other metadata
type MetaInfo struct {
    Page      int `json:"page,omitempty"`
    PerPage   int `json:"per_page,omitempty"`
    Total     int `json:"total,omitempty"`
    TotalPages int `json:"total_pages,omitempty"`
    HasMore   bool `json:"has_more,omitempty"`
}

// RespondJSON sends a JSON response with proper headers
func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
    response := Response{
        Success: status >= 200 && status < 300,
        Data:    payload,
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(response)
}

// RespondError sends an error response
func RespondError(w http.ResponseWriter, status int, code, message string, detail string) {
    response := Response{
        Success: false,
        Error: &ErrorInfo{
            Code:    code,
            Message: message,
            Detail:  detail,
        },
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(response)
}

// RespondPaginated sends a paginated response
func RespondPaginated(w http.ResponseWriter, status int, payload interface{}, page, perPage, total int) {
    totalPages := (total + perPage - 1) / perPage
    hasMore := page < totalPages

    response := Response{
        Success: true,
        Data:    payload,
        Meta: &MetaInfo{
            Page:       page,
            PerPage:    perPage,
            Total:      total,
            TotalPages: totalPages,
            HasMore:    hasMore,
        },
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(response)
}