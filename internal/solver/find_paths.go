package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

// func FindPaths(n *nest.Nest) [][]string {
// 	paths := [][]string{}
// 	blockedEdges := make(map[[2]string]bool)

// 	for {
// 		path := findPath(n, blockedEdges)
// 		if path == nil {
// 			break
// 		}
// 		paths = append(paths, path)

// 		for i:= 0; i < len(path)-1; i++ {
// 			blockedEdges[[2]string{path[i], path[i+1]}] = true
// 			blockedEdges[[2]string{path[i+1], path[i]}] = true
// 		}
// 	}

// 	return paths
// }

// func findPath(n *nest.Nest, blockedEdges map[[2]string]bool) []string {
// 	visited := map[string]bool{n.StartRoom.Name: true}
// 	queue := [][]string{{n.StartRoom.Name}}

// 	for len(queue) > 0 {
// 		path := queue[0]
// 		queue = queue[1:]
// 		current := path[len(path)-1]

// 		if current == n.EndRoom.Name {
// 			return path
// 		}

// 		for _, neighbor := range n.Tunnels[current] {
// 			edge := [2]string{current, neighbor.Name}
// 			if visited[neighbor.Name] || blockedEdges[edge] {
// 				continue
// 			}
// 			visited[neighbor.Name] = true
// 			newPath := append([]string{}, path...)
// 			newPath = append(newPath, neighbor.Name)
// 			queue = append(queue, newPath)
// 		}
// 	}

// 	return nil
// }


type edge struct {
	to, rev, cap int
}

type flowGraph struct {
	nodes []string
	index map[string]int
	edges [][]edge
}

func newFlowGraph() *flowGraph {
	return &flowGraph{index: map[string]int{}}
}

func (g *flowGraph) id(name string) int {
	if i, ok := g.index[name]; ok {
		return i
	}
	i := len(g.nodes)
	g.index[name] = i
	g.nodes = append(g.nodes, name)
	g.edges = append(g.edges, nil)
	return i
}

func (g *flowGraph) addEdge(from, to string, cap int) {
	u, v := g.id(from), g.id(to)
	g.edges[u] = append(g.edges[u], edge{v, len(g.edges[v]), cap})
	g.edges[v] = append(g.edges[v], edge{u, len(g.edges[u]) - 1, 0})
}

func (g *flowGraph) bfs(source, sink int) []int {
	prev := make([]int, len(g.nodes))
	prevEdge := make([]int, len(g.nodes))
	for i := range prev {
		prev[i] = -1
	}
	prev[source] = source
	queue := []int{source}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == sink {
			path := []int{}
			for cur != source {
				path = append([]int{prevEdge[cur]}, path...)
				cur = prev[cur]
			}
			return path
		}
		for i, e := range g.edges[cur] {
			if prev[e.to] == -1 && e.cap > 0 {
				prev[e.to] = cur
				prevEdge[e.to] = i
				queue = append(queue, e.to)
			}
		}
	}
	return nil
}

func FindPaths(n *nest.Nest) [][]string {
	g := newFlowGraph()
	start := n.StartRoom.Name
	end := n.EndRoom.Name

	// Split every intermediate room into _in and _out with capacity 1
	for _, room := range n.Rooms {
		name := room.Name
		if name == start || name == end {
			continue
		}
		g.addEdge(name+"_in", name+"_out", 1)
	}

	// Add tunnel edges using split nodes
	nodeOut := func(name string) string {
		if name == start || name == end {
			return name
		}
		return name + "_out"
	}
	nodeIn := func(name string) string {
		if name == start || name == end {
			return name
		}
		return name + "_in"
	}

	for roomName, neighbors := range n.Tunnels {
		for _, neighbor := range neighbors {
			g.addEdge(nodeOut(roomName), nodeIn(neighbor.Name), 1)
		}
	}

	source := g.id(start)
	sink := g.id(end)

	// Push max flow using BFS augmenting paths
	for {
		edgePath := g.bfs(source, sink)
		if edgePath == nil {
			break
		}
		// Walk the path again to update capacities
		cur := source
		for _, ei := range edgePath {
			e := &g.edges[cur][ei]
			e.cap--
			g.edges[e.to][e.rev].cap++
			cur = e.to
		}
	}

	// Extract actual room-name paths by following used edges (cap went from 1 to 0)
	paths := [][]string{}
	// Outgoing edges from start that were used
	for i, e := range g.edges[source] {
		if g.edges[e.to][e.rev].cap == 1 { // reverse has cap 1 means flow was pushed
			// Follow this flow path to sink
			path := []string{start}
			cur := source
			ei := i
			for cur != sink {
				next := g.edges[cur][ei].to
				roomName := g.nodes[next]
				// Strip _in suffix — we're entering the room
				actualName := roomName
				if len(roomName) > 3 && roomName[len(roomName)-3:] == "_in" {
					actualName = roomName[:len(roomName)-3]
					if actualName != end {
						path = append(path, actualName)
					}
				} else if roomName != end {
					// skip _out nodes silently
				} else {
					path = append(path, end)
				}
				cur = next
				// Find next used edge from cur
				found := false
				for j, ne := range g.edges[cur] {
					if g.edges[ne.to][ne.rev].cap == 1 {
						ei = j
						found = true
						break
					}
				}
				if !found {
					break
				}
			}
			if path[len(path)-1] != end {
				path = append(path, end)
			}
			paths = append(paths, path)
		}
	}

	return paths
}