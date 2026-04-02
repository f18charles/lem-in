// internal/solver/find_paths.go
package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

type Edge struct {
	from string
	to   string
}

func FindAllPaths(n *nest.Nest) [][]*nest.Room {
	capacity := make(map[Edge]int)

	for room, neighbors := range n.Tunnels {
		for _, neighbor := range neighbors {
			fwd := Edge{from: room, to: neighbor.Name}
			bwd := Edge{from: neighbor.Name, to: room}
			if _, exists := capacity[fwd]; !exists {
				capacity[fwd] = 1
				capacity[bwd] = 1
			}
		}
	}

	// flow tracks how much flow we've pushed on each edge (can be -1, 0, or 1)
	flow := make(map[Edge]int)

	var all_paths [][]*nest.Room

	for {
		// BFS on the RESIDUAL graph: an edge (u→v) is usable if
		// capacity[u→v] - flow[u→v] > 0
		parent := make(map[string]string)
		parent[n.StartRoom.Name] = ""
		queue := []string{n.StartRoom.Name}
		found := false

		for len(queue) > 0 && !found {
			curr := queue[0]
			queue = queue[1:]

			if curr == n.EndRoom.Name {
				found = true
				break
			}

			for _, neighbor := range n.Tunnels[curr] {
				next := neighbor.Name
				if _, visited := parent[next]; visited {
					continue
				}
				e := Edge{from: curr, to: next}
				// Residual capacity: can we push more flow this way?
				if capacity[e]-flow[e] > 0 {
					parent[next] = curr
					queue = append(queue, next)
				}
			}
		}

		if !found {
			break // No more augmenting paths
		}

		// Reconstruct the path from parent map
		path_names := []string{}
		curr := n.EndRoom.Name
		for curr != "" {
			path_names = append([]string{curr}, path_names...)
			curr = parent[curr]
		}

		// Update flow along this path
		for i := 0; i < len(path_names)-1; i++ {
			fwd := Edge{from: path_names[i], to: path_names[i+1]}
			rev := Edge{from: path_names[i+1], to: path_names[i]}
			flow[fwd]++
			flow[rev]-- // This is what allows "undoing" a previous path choice
		}

		// Convert name path back to room pointers
		room_path := make([]*nest.Room, len(path_names))
		room_index := make(map[string]*nest.Room)
		room_index[n.StartRoom.Name] = n.StartRoom
		room_index[n.EndRoom.Name] = n.EndRoom
		for room, neighbors := range n.Tunnels {
			for _, neighbor := range neighbors {
				room_index[room] = &nest.Room{Name: room}
				room_index[neighbor.Name] = neighbor
			}
		}
		// Use actual room pointers from the nest
		all_rooms := n.Rooms // assuming Rooms is a slice or map you can index
		_ = all_rooms
		for i, name := range path_names {
			room_path[i] = room_index[name]
		}

		all_paths = append(all_paths, room_path)
	}

	// Extract only the paths that actually carry flow (flow on first edge > 0)
	// With augmenting paths, some intermediate "phantom" paths may cancel out,
	// so we need to recover actual node-disjoint paths from the flow.
	return extractPaths(n, flow)
}

// extractPaths recovers actual start-to-end paths from the final flow values
func extractPaths(n *nest.Nest, flow map[Edge]int) [][]*nest.Room {
	var result [][]*nest.Room

	for {
		// Greedily walk from start to end following edges with flow > 0
		path := []*nest.Room{n.StartRoom}
		curr := n.StartRoom
		visited := map[string]bool{n.StartRoom.Name: true}
		found := true

		for curr.Name != n.EndRoom.Name {
			moved := false
			for _, neighbor := range n.Tunnels[curr.Name] {
				e := Edge{from: curr.Name, to: neighbor.Name}
				if flow[e] > 0 && !visited[neighbor.Name] {
					// Consume this unit of flow
					flow[e]--
					flow[Edge{from: neighbor.Name, to: curr.Name}]++
					path = append(path, neighbor)
					visited[neighbor.Name] = true
					curr = neighbor
					moved = true
					break
				}
			}
			if !moved {
				found = false
				break
			}
		}

		if !found {
			break
		}
		result = append(result, path)
	}

	return result
}
