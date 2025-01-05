// pkg/httputil/validation.go
package httputil

import (
    "encoding/json"
    "net/http"
    "strings"
)

// Validator interface for request validation
type Validator interface {
    Validate() error
}

// DecodeAndValidate decodes JSON request body and validates it
func DecodeAndValidate(r *http.Request, v Validator) error {
    if err := json.NewDecoder(r.Body).Decode(v); err != nil {
        return NewError("invalid_request", "Invalid request body", err.Error())
    }
    
    if err := v.Validate(); err != nil {
        return err
    }
    
    return nil
}

// ParseQueryParams extracts and validates query parameters
func ParseQueryParams(r *http.Request, params ...string) map[string]string {
    result := make(map[string]string)
    query := r.URL.Query()
    
    for _, param := range params {
        if val := query.Get(param); val != "" {
            result[param] = strings.TrimSpace(val)
        }
    }
    
    return result
}