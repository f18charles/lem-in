package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

type Edge struct {
	from string
	to   string
}

func FindAllPaths(n *nest.Nest) [][]*nest.Room {
	paths := [][]*nest.Room{}

	usedEdges := make(map[Edge]bool)

	for {
		path := findPath(n.StartRoom, n.EndRoom, n.Tunnels, usedEdges)

		if path == nil {
			break
		}

		paths = append(paths, path)

		markEdgesUsed(path, usedEdges)
	}

	return paths
}

func findPath(start, end *nest.Room, tunnels map[string][]*nest.Room, usedEdges map[Edge]bool) []*nest.Room {
	queue := [][]*nest.Room{{start}}
	visited := map[string]bool{
		start.Name: true,
	}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]

		last := path[len(path)-1]

		if last.Name == end.Name {
			return path
		}

		for _, next := range tunnels[last.Name] {
			if !visited[next.Name] {
				visited[next.Name] = true

				newPath := append([]*nest.Room{}, path...)
				newPath = append(newPath, next)

				queue = append(queue, newPath)
			}
		}
	}

	return nil
}

func markEdgesUsed(path []*nest.Room, usedEdges map[Edge]bool) {
	for i := 0; i < len(path) - 1; i++ {
		curr := path[i]
		next := path[i+1]

		forward_edge := Edge{curr.Name,next.Name}
		usedEdges[forward_edge] = true
		
		backward_edge := Edge{next.Name,curr.Name}
		usedEdges[backward_edge] = true
		
	}
}