// Graph data processor
// internal/core/graph/processor.go

package graph

import (
    "context"
    
    "github.com/cdaprod/sanity-backend-dev/internal/models"
)

type Processor struct {
    store store.Store
}

func (p *Processor) ProcessGraphData(ctx context.Context, repos []models.Repository) (*models.GraphData, error) {
    nodes := make([]models.GraphNode, len(repos))
    links := make([]models.GraphLink, 0)

    // Create nodes from repositories
    for i, repo := range repos {
        nodes[i] = models.GraphNode{
            ID:          repo.ID,
            Name:        repo.Name,
            Type:        "repository",
            Properties:  p.extractNodeProperties(repo),
        }
    }

    // Generate links between related repositories
    links = p.generateLinks(nodes)

    return &models.GraphData{
        Nodes: nodes,
        Links: links,
        Metadata: models.GraphMetadata{
            TotalNodes: len(nodes),
            TotalLinks: len(links),
            GeneratedAt: time.Now().UTC(),
        },
    }, nil
}
