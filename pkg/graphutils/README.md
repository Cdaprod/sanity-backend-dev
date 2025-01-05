# sanity-backend-dev/pkg/graphutils

This graphutil package provides:

1. Core Types:
   - Node & Link structures for graph representation
   - Position & Effects for visualization
   - Graph builder for easy construction

2. Layout:
   - Force-directed graph layout
   - 3D positioning 
   - Customizable layout options

3. Clustering:
   - Node clustering based on properties
   - Customizable clustering criteria
   - Size and distance thresholds

4. Analysis:
   - Node metrics (degree, centrality)
   - Connected component finding
   - Graph traversal utilities

Example usage:

```go
// Create a graph
builder := graphutil.NewGraphBuilder()

// Add nodes
builder.AddNode(&graphutil.Node{
    ID:    "repo1",
    Name:  "my-repo",
    Type:  "repository",
    Group: "go",
    Properties: map[string]interface{}{
        "stars": 100,
    },
})

// Add links
builder.AddLink(&graphutil.Link{
    Source: "repo1",
    Target: "repo2",
    Type:   "dependency",
})

// Build graph
graph := builder.Build()

// Apply layout
graphutil.ApplyForceDirectedLayout(graph, graphutil.LayoutOption{
    Width:     1000,
    Height:    1000,
    Depth:     1000,
    Gravity:   0.1,
    Repulsion: 100,
})

// Analyze components
components := graphutil.FindConnectedComponents(graph)
```