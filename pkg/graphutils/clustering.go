// pkg/graphutil/clustering.go
package graphutil

import (
    "math"
    "sort"
)

// ClusterOption defines options for clustering
type ClusterOption struct {
    GroupBy      string  // Property to group by
    MinSize      float64 // Minimum cluster size
    MaxDistance  float64 // Maximum distance between cluster members
}

// ClusterNodes groups nodes based on properties
func ClusterNodes(nodes []*Node, opt ClusterOption) map[string][]*Node {
    clusters := make(map[string][]*Node)
    
    for _, node := range nodes {
        var key string
        switch opt.GroupBy {
        case "group":
            key = node.Group
        case "type":
            key = node.Type
        default:
            if val, ok := node.Properties[opt.GroupBy]; ok {
                key = fmt.Sprintf("%v", val)
            }
        }
        
        if key != "" {
            clusters[key] = append(clusters[key], node)
        }
    }
    
    // Filter small clusters
    for key, members := range clusters {
        if float64(len(members)) < opt.MinSize {
            delete(clusters, key)
        }
    }
    
    return clusters
}