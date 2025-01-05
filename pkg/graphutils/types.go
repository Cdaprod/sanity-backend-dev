// pkg/graphutil/types.go
package graphutil

import (
    "time"
)

// Node represents a graph node with position and attributes
type Node struct {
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

// Link represents a connection between nodes
type Link struct {
    Source     string                 `json:"source"`
    Target     string                 `json:"target"`
    Type       string                 `json:"type"`
    Value      float64                `json:"value"`
    Properties map[string]interface{} `json:"properties,omitempty"`
}

// Position represents 3D coordinates
type Position struct {
    X float64 `json:"x"`
    Y float64 `json:"y"`
    Z float64 `json:"z"`
}

// Effects defines visual effects for nodes
type Effects struct {
    Glow      *GlowEffect     `json:"glow,omitempty"`
    Vortex    *VortexEffect   `json:"vortex,omitempty"`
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

// Graph represents the complete graph structure
type Graph struct {
    Nodes    []*Node    `json:"nodes"`
    Links    []*Link    `json:"links"`
    Metadata *Metadata  `json:"metadata,omitempty"`
}

type Metadata struct {
    TotalNodes   int       `json:"total_nodes"`
    TotalLinks   int       `json:"total_links"`
    GeneratedAt  time.Time `json:"generated_at"`
    Source       string    `json:"source"`
    Version      string    `json:"version"`
}

// pkg/graphutil/builder.go
package graphutil

// GraphBuilder helps construct graphs incrementally
type GraphBuilder struct {
    nodes map[string]*Node
    links []*Link
}

func NewGraphBuilder() *GraphBuilder {
    return &GraphBuilder{
        nodes: make(map[string]*Node),
        links: make(map[string]*Link),
    }
}

func (b *GraphBuilder) AddNode(node *Node) *GraphBuilder {
    b.nodes[node.ID] = node
    return b
}

func (b *GraphBuilder) AddLink(link *Link) *GraphBuilder {
    if _, hasSource := b.nodes[link.Source]; !hasSource {
        return b
    }
    if _, hasTarget := b.nodes[link.Target]; !hasTarget {
        return b
    }
    b.links = append(b.links, link)
    return b
}

func (b *GraphBuilder) Build() *Graph {
    nodes := make([]*Node, 0, len(b.nodes))
    for _, node := range b.nodes {
        nodes = append(nodes, node)
    }

    return &Graph{
        Nodes: nodes,
        Links: b.links,
        Metadata: &Metadata{
            TotalNodes:  len(nodes),
            TotalLinks:  len(b.links),
            GeneratedAt: time.Now().UTC(),
            Source:     "GraphBuilder",
            Version:    "1.0.0",
        },
    }
}