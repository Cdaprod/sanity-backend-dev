<!-- cdaprod:branding:start -->
<p align="center">
  <img src="https://raw.githubusercontent.com/Cdaprod/Cdaprod/main/assets/branding/logo.svg#gh-light-mode-only" alt="Cdaprod/" width="80%">
  <img src="https://raw.githubusercontent.com/Cdaprod/Cdaprod/main/assets/branding/logo-dark.svg#gh-dark-mode-only" alt="Cdaprod/" width="80%">
</p>
<!-- cdaprod:branding:end -->

# Sanity Backend Development

Backend service for enriching GitHub repository data with narrative content from Sanity CMS and providing graph visualization data for [sanity-cdaprod-dev](https://github.com/Cdaprod/sanity-cdaprod-dev).

## Architecture Overview

```mermaid
graph LR
    A[GitHub GraphQL API] -->|Repository Data| B[GitHub Client]
    C[Sanity CMS] -->|Narrative Data| D[Sanity Client]
    B --> E[Graph Processor]
    D --> E
    E -->|Enhanced Graph Data| F[HTTP API]
    F -->|JSON Response| G[Next.js Frontend]
```

## Core Components

### GitHub Integration (`internal/core/github/`)

```go
// Fetch repository data with automated pagination
client := github.NewClient(token, username)
repositories, err := client.FetchRepositories(ctx)

// Check for Dockerfile and workflows
type Repository struct {
    ID            string
    Name          string
    HasDockerfile bool
    HasWorkflows  bool
    // ... other fields
}
```

### Sanity Integration (`internal/core/sanity/`)

```go
// Sync repository data to Sanity
syncer := sanity.NewSyncer(client, store, cache, sanity.SyncOptions{
    BatchSize: 50,
    Concurrency: 5,
})

// Start periodic sync
syncer.StartPeriodicSync(ctx, 1*time.Hour)
```

### Graph Utilities (`pkg/graphutil/`)

Graph data structures and processing:

```go
type Node struct {
    ID           string
    Name         string
    Type         string
    Position     Position
    Effects      *Effects
}

type Graph struct {
    Nodes    []*Node
    Links    []*Link
    Metadata *Metadata
}
```

Layout and effects:

```go
// Apply force-directed layout
graphutil.ApplyForceDirectedLayout(graph, graphutil.LayoutOption{
    Width:     1000,
    Height:    1000,
    Depth:     1000,
    Gravity:   0.1,
    Repulsion: 100,
})
```

### HTTP Utilities (`pkg/httputil/`)

Standardized API responses:

```go
// Success response
httputil.RespondJSON(w, http.StatusOK, graph)

// Error response
httputil.RespondError(w, 
    http.StatusInternalServerError,
    "graph_error",
    "Failed to get graph data",
    err.Error())
```

## API Endpoints

### Graph Data

```http
GET /api/v1/graph/full
Response: {
    "success": true,
    "data": {
        "nodes": [...],
        "links": [...],
        "metadata": {
            "totalNodes": 100,
            "totalLinks": 150,
            "generatedAt": "2024-01-05T12:00:00Z"
        }
    }
}
```

### Repository Operations

```http
POST /api/v1/github/sync
Response: {
    "success": true,
    "data": {
        "syncedAt": "2024-01-05T12:00:00Z",
        "reposCount": 50
    }
}
```

## Getting Started

### Prerequisites

- Go 1.21+
- Docker
- GitHub Personal Access Token
- Sanity Project Credentials

### Environment Variables

```env
GITHUB_TOKEN=your_github_token
GITHUB_USERNAME=your_username
SANITY_PROJECT_ID=your_project_id
SANITY_DATASET=your_dataset
SANITY_TOKEN=your_token
PORT=8080
```

### Running the Service

#### Development mode:

```bash
# With Docker
docker-compose -f docker-compose.yaml -f docker-compose.override.yaml up -d

# Without Docker
go run ./cmd/server
```

#### Production mode:

```bash
docker-compose up -d
```

## Development

### Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── internal/
│   ├── core/
│   │   ├── github/          # GitHub integration
│   │   └── sanity/          # Sanity integration
│   └── store/               # Data storage
├── pkg/
│   ├── graphutil/           # Graph processing
│   └── httputil/            # HTTP utilities
└── scripts/
```

### Building

```bash
# Build binary
go build -o bin/server ./cmd/server

# Build Docker image
docker build -t sanity-backend .
```

### Testing

```bash
# Run all tests
go test ./...

# Run specific package tests
go test ./pkg/graphutil
go test ./internal/core/github
```

## Integration with Frontend

Example Next.js API route:
```typescript
// pages/api/github-graph/[...action].ts
import type { NextApiRequest, NextApiResponse } from 'next'
import type { APIResponse, GraphData } from '@/lib/types'

export default async function handler(
  req: NextApiRequest,
  res: NextApiResponse<APIResponse<GraphData>>
) {
  const response = await fetch('http://localhost:8080/api/v1/graph')
  const data = await response.json()
  res.status(200).json(data)
}
```

Frontend usage:
```typescript
// pages/repos/index.tsx
const { data: graphData } = useSWR<GraphData>('/api/github-graph/enhanced')

return (
  <GraphVisualization
    data={graphData}
    onNodeClick={(node) => {
      // Handle node click
    }}
  />
)
```

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Contact

David Cannan - [@cdaprod](https://twitter.com/cdaprod)

Project Link: [https://github.com/Cdaprod/sanity-backend-dev](https://github.com/Cdaprod/sanity-backend-dev)