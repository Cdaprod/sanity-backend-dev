# sanity-backend-dev/pkg/httputils

This httputil package provides everything needed for clean API communication between your Next.js frontend and Go backend:

1. Standardized Response Format:
 
```typescript
// Frontend types
interface APIResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    detail?: string;
  };
  meta?: {
    page: number;
    per_page: number;
    total: number;
    total_pages: number;
    has_more: boolean;
  };
}
```

2. Common Middleware:
   - CORS handling for Next.js
   - Request ID tracking
   - Timeout handling
   - Error standardization

3. Validation Utilities:
   - Request body validation
   - Query parameter parsing
   - Type-safe request handling

4. WebSocket Support:
   - Real-time updates
   - Connection management
   - Broadcast capability

Example usage in your Go backend:

```go
func (h *GraphHandler) GetEnrichedGraph(w http.ResponseWriter, r *http.Request) {
    graph, err := h.service.GetEnrichedGraph(r.Context())
    if err != nil {
        httputil.RespondError(w, 
            http.StatusInternalServerError,
            "graph_error",
            "Failed to get graph data",
            err.Error())
        return
    }

    httputil.RespondJSON(w, http.StatusOK, graph)
}
```

Example Next.js API Route:

```typescript
// pages/api/github-graph/[...action].ts
import type { NextApiRequest, NextApiResponse } from 'next'
import type { APIResponse } from '@/lib/types'
import { GraphData } from '@/lib/types'

export default async function handler(
  req: NextApiRequest,
  res: NextApiResponse<APIResponse<GraphData>>
) {
  try {
    const response = await fetch('http://localhost:8080/api/v1/graph')
    const data = await response.json()
    res.status(200).json(data)
  } catch (error) {
    res.status(500).json({
      success: false,
      error: {
        code: 'internal_error',
        message: 'Failed to fetch graph data',
        detail: error.message
      }
    })
  }
}
```

This ensures:
1. Consistent error handling
2. Type-safe API responses
3. Proper CORS handling
4. Real-time updates capability
5. Clean API structure