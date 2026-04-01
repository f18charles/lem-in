package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

func FindAllPaths(n *nest.Nest) [][]*nest.Room {
	paths := [][]*nest.Room{}

	available_tunnels := copyTunnels(n.Tunnels)

	for {
		path := findPath(n.StartRoom, n.EndRoom, available_tunnels)
		if path == nil {
			break
		}
		paths = append(paths, path)
		removePath(path, available_tunnels)
	}

	return paths
}

func copyTunnels(tunnels map[string][]*nest.Room) map[string][]*nest.Room {
	copy := make(map[string][]*nest.Room)
	for name, rooms := range tunnels {
		copy[name] = append([]*nest.Room{}, rooms...)
	}
	return copy
}

func findPath(start, end *nest.Room, tunnels map[string][]*nest.Room) []*nest.Room {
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

func removePath(path []*nest.Room, tunnels map[string][]*nest.Room) {
	for i := 1; i < len(path)-1; i++ {
        roomName := path[i].Name
        
        // Remove this room from all adjacency lists
        for key := range tunnels {
            tunnels[key] = filterRoom(tunnels[key], roomName)
        }
        
        // Remove this room's own connections
        delete(tunnels, roomName)
    }
}

func filterRoom(rooms []*nest.Room, name string) []*nest.Room {
    filtered := []*nest.Room{}
    for _, r := range rooms {
        if r.Name != name {
            filtered = append(filtered, r)
        }
    }
    return filtered
}