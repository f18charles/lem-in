package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

func FindPaths(n *nest.Nest) [][]string {
	paths := [][]string{}
	blockedEdges := make(map[[2]string]bool)

	for {
		path := findPath(n, blockedEdges)
		if path == nil {
			break
		}
		paths = append(paths, path)

		for i:= 0; i < len(path)-1; i++ {
			blockedEdges[[2]string{path[i], path[i+1]}] = true
			blockedEdges[[2]string{path[i+1], path[i]}] = true
		}
	}

	return paths
}

func findPath(n *nest.Nest, blockedEdges map[[2]string]bool) []string {
	visited := map[string]bool{n.StartRoom.Name: true}
	queue := [][]string{{n.StartRoom.Name}}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		current := path[len(path)-1]

		if current == n.EndRoom.Name {
			return path
		}

		for _, neighbor := range n.Tunnels[current] {
			edge := [2]string{current, neighbor.Name}
			if visited[neighbor.Name] || blockedEdges[edge] {
				continue
			}
			visited[neighbor.Name] = true
			newPath := append([]string{}, path...)
			newPath = append(newPath, neighbor.Name)
			queue = append(queue, newPath)
		}
	}

	return nil
}
