// internal/models/github.go
package models

import "time"

type Repository struct {
    ID              string    `json:"id"`
    Name            string    `json:"name"`
    Description     string    `json:"description"`
    URL             string    `json:"url"`
    StargazerCount  int       `json:"stargazer_count"`
    ForksCount      int       `json:"forks_count"`
    Language        string    `json:"language"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
    PushedAt        time.Time `json:"pushed_at"`
    Topics          []string  `json:"topics"`
    HasDockerfile   bool      `json:"has_dockerfile"`
    HasWorkflows    bool      `json:"has_workflows"`
    Languages       []string  `json:"languages"`
}

// internal/models/graph.go
type GraphNode struct {
    ID           string                 `json:"id"`
    Name         string                 `json:"name"`
    Type         string                 `json:"type"`
    Description  string                 `json:"description,omitempty"`
    Group        string                 `json:"group,omitempty"`
    Color        string                 `json:"color,omitempty"`
    Size         float64                `json:"size,omitempty"`
    Position     Position               `json:"position"`
    Properties   map[string]interface{} `json:"properties,omitempty"`
    Capabilities []string               `json:"capabilities,omitempty"`
    Effects      *Effects               `json:"effects,omitempty"`
}

type GraphLink struct {
    Source   string                 `json:"source"`
    Target   string                 `json:"target"`
    Type     string                 `json:"type"`
    Value    float64                `json:"value"`
    Properties map[string]interface{} `json:"properties,omitempty"`
}

type Position struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
    Z float64 `json:"z"`
}

type Effects struct {
    Glow     *GlowEffect     `json:"glow,omitempty"`
    Vortex   *VortexEffect   `json:"vortex,omitempty"`
    Particles *ParticleEffect `json:"particles,omitempty"`
}

type GlowEffect struct {
    Intensity float64 `json:"intensity"`
    Color     string  `json:"color"`
    Pulse     bool    `json:"pulse,omitempty"`
}

type VortexEffect struct {
    Color string `json:"color"`
}

type ParticleEffect struct {
    Count int    `json:"count"`
    Color string `json:"color"`
}

type GraphData struct {
    Nodes    []GraphNode   `json:"nodes"`
    Links    []GraphLink   `json:"links"`
    Metadata GraphMetadata `json:"metadata"`
}

type GraphMetadata struct {
    TotalNodes   int       `json:"total_nodes"`
    TotalLinks   int       `json:"total_links"`
    GeneratedAt  time.Time `json:"generated_at"`
    Source       string    `json:"source"`
    Version      string    `json:"version"`
}

// internal/models/sanity.go
type SanityDocument struct {
    ID          string                 `json:"_id"`
    Type        string                 `json:"_type"`
    CreatedAt   time.Time             `json:"_createdAt"`
    UpdatedAt   time.Time             `json:"_updatedAt"`
    Rev         string                `json:"_rev"`
    Properties  map[string]interface{} `json:"properties,omitempty"`
}

type NarrativeData struct {
    ID              string   `json:"_id"`
    RepoName        string   `json:"repo"`
    Title           string   `json:"repo_post_title"`
    Body            string   `json:"repo_post_body"`
    HighlightColor  string   `json:"highlight_color"`
    Group           string   `json:"group"`
    Size            float64  `json:"size"`
    Capabilities    []string `json:"capabilities"`
    RelatedRepos    []string `json:"related_repos"`
}