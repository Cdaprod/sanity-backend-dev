// pkg/graphutil/analysis.go
package graphutil

// NodeMetrics contains various centrality measures
type NodeMetrics struct {
    Degree             int     // Number of connections
    BetweennessCentrality float64 // Path betweenness
    ClusterCoefficient   float64 // Local clustering
}

// AnalyzeNode computes metrics for a node
func AnalyzeNode(graph *Graph, nodeID string) *NodeMetrics {
    metrics := &NodeMetrics{}
    
    // Calculate degree
    for _, link := range graph.Links {
        if link.Source == nodeID || link.Target == nodeID {
            metrics.Degree++
        }
    }
    
    // Add more complex analysis as needed
    
    return metrics
}

// FindConnectedComponents identifies isolated subgraphs
func FindConnectedComponents(graph *Graph) [][]*Node {
    visited := make(map[string]bool)
    components := make([][]*Node, 0)
    
    for _, node := range graph.Nodes {
        if !visited[node.ID] {
            component := traverseComponent(graph, node, visited)
            components = append(components, component)
        }
    }
    
    return components
}

func traverseComponent(graph *Graph, start *Node, visited map[string]bool) []*Node {
    component := []*Node{start}
    visited[start.ID] = true
    
    queue := []*Node{start}
    for len(queue) > 0 {
        node := queue[0]
        queue = queue[1:]
        
        // Find neighbors
        for _, link := range graph.Links {
            var neighborID string
            if link.Source == node.ID {
                neighborID = link.Target
            } else if link.Target == node.ID {
                neighborID = link.Source
            } else {
                continue
            }
            
            if !visited[neighborID] {
                for _, n := range graph.Nodes {
                    if n.ID == neighborID {
                        visited[neighborID] = true
                        component = append(component, n)
                        queue = append(queue, n)
                        break
                    }
                }
            }
        }
    }
    
    return component
}