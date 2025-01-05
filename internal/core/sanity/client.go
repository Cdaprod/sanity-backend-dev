// internal/core/sanity/client.go
package sanity

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "time"

    "github.com/cdaprod/sanity-backend-dev/internal/models"
)

type Client struct {
    httpClient  *http.Client
    projectID   string
    dataset     string
    apiVersion  string
    token       string
    baseURL     string
}

func NewClient(projectID, dataset, token string) *Client {
    return &Client{
        httpClient:  &http.Client{Timeout: time.Second * 30},
        projectID:   projectID,
        dataset:     dataset,
        apiVersion:  "v2023-01-01", // Update this to match your Sanity version
        token:       token,
        baseURL:     fmt.Sprintf("https://%s.api.sanity.io", projectID),
    }
}

// Create or replace a document in Sanity
func (c *Client) CreateOrReplace(ctx context.Context, doc interface{}, id string) error {
    url := fmt.Sprintf("%s/%s/data/mutate/%s?returnIds=true", 
        c.baseURL, c.apiVersion, c.dataset)

    mutation := map[string]interface{}{
        "mutations": []interface{}{
            map[string]interface{}{
                "createOrReplace": map[string]interface{}{
                    "_id": id,
                    ...doc,
                },
            },
        },
    }

    body, err := json.Marshal(mutation)
    if err != nil {
        return fmt.Errorf("failed to marshal mutation: %w", err)
    }

    req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(body))
    if err != nil {
        return fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+c.token)

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("failed to execute request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("sanity API returned status: %d", resp.StatusCode)
    }

    return nil
}

// Fetch all documents of a specific type
func (c *Client) FetchDocuments(ctx context.Context, docType string) ([]map[string]interface{}, error) {
    query := fmt.Sprintf(`*[_type == "%s"]`, docType)
    url := fmt.Sprintf("%s/%s/data/query/%s?query=%s", 
        c.baseURL, c.apiVersion, c.dataset, query)

    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create request: %w", err)
    }

    req.Header.Set("Authorization", "Bearer "+c.token)

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return nil, fmt.Errorf("failed to execute request: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("sanity API returned status: %d", resp.StatusCode)
    }

    var result struct {
        Result []map[string]interface{} `json:"result"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, fmt.Errorf("failed to decode response: %w", err)
    }

    return result.Result, nil
}

// Sync repository to Sanity
func (c *Client) SyncRepository(ctx context.Context, repo *models.Repository) error {
    // Convert repository to Sanity document format
    doc := map[string]interface{}{
        "_type":         "repository",
        "name":         repo.Name,
        "description":  repo.Description,
        "url":          repo.URL,
        "stargazerCount": repo.StargazerCount,
        "forksCount":    repo.ForksCount,
        "language":      repo.Language,
        "languages":     repo.Languages,
        "createdAt":     repo.CreatedAt.Format(time.RFC3339),
        "updatedAt":     repo.UpdatedAt.Format(time.RFC3339),
        "pushedAt":      repo.PushedAt.Format(time.RFC3339),
        "hasDockerfile": repo.HasDockerfile,
        "hasWorkflows":  repo.HasWorkflows,
    }

    // Use repository ID as Sanity document ID
    return c.CreateOrReplace(ctx, doc, fmt.Sprintf("repository-%s", repo.ID))
}

// Sync narrative data to Sanity
func (c *Client) SyncNarrative(ctx context.Context, narrative *models.NarrativeData) error {
    doc := map[string]interface{}{
        "_type":          "narrative",
        "repoName":       narrative.RepoName,
        "title":          narrative.Title,
        "body":           narrative.Body,
        "highlightColor": narrative.HighlightColor,
        "group":          narrative.Group,
        "size":           narrative.Size,
        "capabilities":   narrative.Capabilities,
        "relatedRepos":   narrative.RelatedRepos,
    }

    return c.CreateOrReplace(ctx, doc, fmt.Sprintf("narrative-%s", narrative.ID))
}

// Sync graph metadata to Sanity
func (c *Client) SyncGraphMetadata(ctx context.Context, graphData *models.GraphData) error {
    doc := map[string]interface{}{
        "_type":      "graphMetadata",
        "totalNodes": graphData.Metadata.TotalNodes,
        "totalLinks": graphData.Metadata.TotalLinks,
        "generatedAt": graphData.Metadata.GeneratedAt.Format(time.RFC3339),
        "source":     graphData.Metadata.Source,
        "version":    graphData.Metadata.Version,
    }

    return c.CreateOrReplace(ctx, doc, "graphMetadata")
}

// Get narratives from Sanity
func (c *Client) GetNarratives(ctx context.Context) ([]*models.NarrativeData, error) {
    docs, err := c.FetchDocuments(ctx, "narrative")
    if err != nil {
        return nil, err
    }

    var narratives []*models.NarrativeData
    for _, doc := range docs {
        narrative := &models.NarrativeData{
            ID:            doc["_id"].(string),
            RepoName:      doc["repoName"].(string),
            Title:         doc["title"].(string),
            Body:          doc["body"].(string),
            HighlightColor: doc["highlightColor"].(string),
            Group:         doc["group"].(string),
        }

        if size, ok := doc["size"].(float64); ok {
            narrative.Size = size
        }

        if capabilities, ok := doc["capabilities"].([]interface{}); ok {
            for _, cap := range capabilities {
                narrative.Capabilities = append(narrative.Capabilities, cap.(string))
            }
        }

        if related, ok := doc["relatedRepos"].([]interface{}); ok {
            for _, repo := range related {
                narrative.RelatedRepos = append(narrative.RelatedRepos, repo.(string))
            }
        }

        narratives = append(narratives, narrative)
    }

    return narratives, nil
}