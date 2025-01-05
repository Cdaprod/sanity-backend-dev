
// pkg/graphutil/layout.go
package graphutil

import (
    "math"
    "math/rand"
)

// LayoutOption defines options for graph layout
type LayoutOption struct {
    Width     float64
    Height    float64
    Depth     float64
    Padding   float64
    Gravity   float64
    Repulsion float64
}

// ApplyForceDirectedLayout applies force-directed layout to nodes
func ApplyForceDirectedLayout(graph *Graph, opt LayoutOption) {
    iterations := 100
    temperature := opt.Width * 0.1

    // Initialize random positions if not set
    for _, node := range graph.Nodes {
        if node.Position.X == 0 && node.Position.Y == 0 && node.Position.Z == 0 {
            node.Position = Position{
                X: rand.Float64() * opt.Width,
                Y: rand.Float64() * opt.Height,
                Z: rand.Float64() * opt.Depth,
            }
        }
    }

    for i := 0; i < iterations; i++ {
        // Calculate repulsive forces
        for _, n1 := range graph.Nodes {
            for _, n2 := range graph.Nodes {
                if n1 == n2 {
                    continue
                }
                dx := n1.Position.X - n2.Position.X
                dy := n1.Position.Y - n2.Position.Y
                dz := n1.Position.Z - n2.Position.Z
                
                distance := math.Sqrt(dx*dx + dy*dy + dz*dz)
                if distance < 1 {
                    distance = 1
                }
                
                force := opt.Repulsion / (distance * distance)
                
                n1.Position.X += dx * force / distance
                n1.Position.Y += dy * force / distance
                n1.Position.Z += dz * force / distance
            }
        }
        
        // Apply gravity towards center
        center := Position{
            X: opt.Width / 2,
            Y: opt.Height / 2,
            Z: opt.Depth / 2,
        }
        
        for _, node := range graph.Nodes {
            dx := center.X - node.Position.X
            dy := center.Y - node.Position.Y
            dz := center.Z - node.Position.Z
            
            node.Position.X += dx * opt.Gravity
            node.Position.Y += dy * opt.Gravity
            node.Position.Z += dz * opt.Gravity
        }
        
        // Cool down
        temperature *= 0.95
    }
}
