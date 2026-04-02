// internal/solver/find_paths.go
package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

type Edge struct {
	from string
	to   string
}

// FindAllPaths finds up to MAX_PATHS edge-disjoint paths
func FindAllPaths(n *nest.Nest) [][]*nest.Room {
	paths := [][]*nest.Room{}
	usedEdges := make(map[Edge]bool)

	const MAX_PATHS = 6 // Limit to prevent slowness

	for len(paths) < MAX_PATHS {
		path := findPath(n.StartRoom, n.EndRoom, n.Tunnels, usedEdges)

		if path == nil {
			break // No more paths available
		}

		paths = append(paths, path)
		markEdgesUsed(path, usedEdges)
	}

	return paths
}

// findPath finds one path using BFS with parent tracking
func findPath(start, end *nest.Room, tunnels map[string][]*nest.Room, usedEdges map[Edge]bool) []*nest.Room {
	// Track parent of each room for path reconstruction
	parent := make(map[string]*nest.Room)
	parent[start.Name] = nil // Start has no parent

	// BFS queue and visited set
	queue := []*nest.Room{start}
	visited := map[string]bool{start.Name: true}

	// BFS loop
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		// Found the end?
		if curr.Name == end.Name {
			return reconstructPath(parent, start, end)
		}

		// Explore neighbors
		for _, next := range tunnels[curr.Name] {
			edge := Edge{from: curr.Name, to: next.Name}

			// Skip if edge is used or room is visited
			if usedEdges[edge] || visited[next.Name] {
				continue
			}

			visited[next.Name] = true
			parent[next.Name] = curr // Remember how we got here
			queue = append(queue, next)
		}
	}

	return nil // No path found
}

// markEdgesUsed marks all edges in a path as used (bidirectional)
func markEdgesUsed(path []*nest.Room, usedEdges map[Edge]bool) {
	for i := 0; i < len(path)-1; i++ {
		curr := path[i]
		next := path[i+1]

		// Mark forward edge
		forwardEdge := Edge{from: curr.Name, to: next.Name}
		usedEdges[forwardEdge] = true

		// Mark backward edge (tunnels are bidirectional)
		backwardEdge := Edge{from: next.Name, to: curr.Name}
		usedEdges[backwardEdge] = true
	}
}

// reconstructPath builds the path by walking backwards from end to start
func reconstructPath(parent map[string]*nest.Room, start, end *nest.Room) []*nest.Room {
	path := []*nest.Room{}
	curr := end

	// Walk backwards using parent pointers
	for curr != nil {
		// CRITICAL FIX: Add curr to the front of the path
		path = append([]*nest.Room{curr}, path...)
		curr = parent[curr.Name]
	}

	return path
}
