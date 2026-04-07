package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

func FindPaths(n *nest.Nest) [][]string {
	paths := [][]string{}
	blocked := make(map[string]bool)

	for {
		path := findPath(n, blocked)
		if path == nil {
			break
		}
		paths = append(paths, path)
		for _, room := range path[1 : len(path)-1] {
			blocked[room] = true
		}
	}

	return paths
}

func findPath(n *nest.Nest, blocked map[string]bool) []string {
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
			if !visited[neighbor.Name] && !blocked[neighbor.Name] {
				visited[neighbor.Name] = true
				new_path := append([]string{}, path...)
				new_path = append(new_path, neighbor.Name)
				queue = append(queue, new_path)
			}
		}
	}

	return nil
}
