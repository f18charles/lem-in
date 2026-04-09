package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"sort"
	"strings"
)

type edge struct {
	to, rev, cap, origCap int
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
	g.edges[u] = append(g.edges[u], edge{v, len(g.edges[v]), cap, cap})
	g.edges[v] = append(g.edges[v], edge{u, len(g.edges[u]) - 1, 0, 0})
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

// maxFlowCount returns the maximum number of vertex-disjoint paths
// from start to end using node-splitting max-flow.
func maxFlowCount(n *nest.Nest) int {
	g := newFlowGraph()
	start := n.StartRoom.Name
	end := n.EndRoom.Name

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

	sortedRooms := make([]*nest.Room, len(n.Rooms))
	copy(sortedRooms, n.Rooms)
	sort.Slice(sortedRooms, func(i, j int) bool {
		return sortedRooms[i].Name < sortedRooms[j].Name
	})
	for _, room := range sortedRooms {
		name := room.Name
		if name == start || name == end {
			continue
		}
		g.addEdge(nodeIn(name), nodeOut(name), 1)
	}

	roomNames := make([]string, 0, len(n.Tunnels))
	for roomName := range n.Tunnels {
		roomNames = append(roomNames, roomName)
	}
	sort.Strings(roomNames)
	for _, roomName := range roomNames {
		neighbors := n.Tunnels[roomName]
		sorted := make([]*nest.Room, len(neighbors))
		copy(sorted, neighbors)
		sort.Slice(sorted, func(i, j int) bool {
			return sorted[i].Name < sorted[j].Name
		})
		for _, nb := range sorted {
			g.addEdge(nodeOut(roomName), nodeIn(nb.Name), 1)
		}
	}

	source := g.id(start)
	sink := g.id(end)

	count := 0
	for {
		edgePath := g.bfs(source, sink)
		if edgePath == nil {
			break
		}
		count++
		cur := source
		for _, ei := range edgePath {
			e := &g.edges[cur][ei]
			e.cap--
			g.edges[e.to][e.rev].cap++
			cur = e.to
		}
	}
	return count
}

// bfsPath finds one shortest path from start to end avoiding blockedRooms,
// using plain BFS on room names (no node splitting needed here).
func bfsPath(n *nest.Nest, blockedRooms map[string]bool) []string {
	start := n.StartRoom.Name
	end := n.EndRoom.Name

	visited := map[string]bool{start: true}
	queue := [][]string{{start}}

	// Sort neighbors for determinism
	neighbors := func(room string) []string {
		nbs := n.Tunnels[room]
		names := make([]string, len(nbs))
		for i, nb := range nbs {
			names[i] = nb.Name
		}
		sort.Strings(names)
		return names
	}

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		cur := path[len(path)-1]

		if cur == end {
			return path
		}

		for _, nb := range neighbors(cur) {
			if visited[nb] {
				continue
			}
			if nb != end && blockedRooms[nb] {
				continue
			}
			visited[nb] = true
			newPath := make([]string, len(path)+1)
			copy(newPath, path)
			newPath[len(path)] = nb
			queue = append(queue, newPath)
		}
	}
	return nil
}

func FindPaths(n *nest.Nest) [][]string {
	g := newFlowGraph()
	start := n.StartRoom.Name
	end := n.EndRoom.Name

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

	sortedRooms := make([]*nest.Room, len(n.Rooms))
	copy(sortedRooms, n.Rooms)
	sort.Slice(sortedRooms, func(i, j int) bool {
		return sortedRooms[i].Name < sortedRooms[j].Name
	})
	for _, room := range sortedRooms {
		name := room.Name
		if name == start || name == end {
			continue
		}
		g.addEdge(nodeIn(name), nodeOut(name), 1)
	}

	roomNames := make([]string, 0, len(n.Tunnels))
	for roomName := range n.Tunnels {
		roomNames = append(roomNames, roomName)
	}
	sort.Strings(roomNames)
	for _, roomName := range roomNames {
		neighbors := n.Tunnels[roomName]
		sorted := make([]*nest.Room, len(neighbors))
		copy(sorted, neighbors)
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name < sorted[j].Name })
		for _, nb := range sorted {
			g.addEdge(nodeOut(roomName), nodeIn(nb.Name), 1)
		}
	}

	source := g.id(start)
	sink := g.id(end)

	// Run Edmonds-Karp max-flow
	for {
		edgePath := g.bfs(source, sink)
		if edgePath == nil {
			break
		}
		cur := source
		for _, ei := range edgePath {
			e := &g.edges[cur][ei]
			e.cap--
			g.edges[e.to][e.rev].cap++
			cur = e.to
		}
	}

	// Extract paths by tracing saturated forward edges from source.
	// A forward edge carried flow if: original cap was 1, now cap == 0
	// i.e. g.edges[ne.to][ne.rev].cap == 1 (reverse gained capacity)
	//
	// We use a "used" flag to prevent tracing the same edge twice.
	used := make([][]bool, len(g.edges))
	for i := range used {
		used[i] = make([]bool, len(g.edges[i]))
	}

	allPaths := [][]string{}

	for {
		// Find an unused saturated outgoing edge from source
		startEi := -1
		for ei := range g.edges[source] {
			e := g.edges[source][ei]
			if !used[source][ei] && e.origCap == 1 && e.origCap == 1 && e.cap == 0 {
				startEi = ei
				break
			}
		}
		if startEi == -1 {
			break
		}

		// Trace one full path from source to sink
		nodePath := []int{source}
		edgePath := [][2]int{{source, startEi}}
		cur := g.edges[source][startEi].to
		nodePath = append(nodePath, cur)

		for cur != sink {
			moved := false
			for ei := range g.edges[cur] {
				e := g.edges[cur][ei]
				if !used[cur][ei] && e.origCap == 1 && e.cap == 0 {
					edgePath = append(edgePath, [2]int{cur, ei})
					cur = e.to
					nodePath = append(nodePath, cur)
					moved = true
					break
				}
			}
			if !moved {
				break
			}
		}

		if cur != sink {
			break // shouldn't happen with valid flow
		}

		// Mark edges used
		for _, ep := range edgePath {
			used[ep[0]][ep[1]] = true
		}

		// Convert node path to room names (collapse _in/_out pairs)
		roomPath := []string{}
		for _, nodeIdx := range nodePath {
			name := g.nodes[nodeIdx]
			if strings.HasSuffix(name, "_out") {
				continue // skip internal _out nodes
			}
			// Strip _in suffix to get actual room name
			if strings.HasSuffix(name, "_in") {
				name = name[:len(name)-3]
			}
			roomPath = append(roomPath, name)
		}
		allPaths = append(allPaths, roomPath)
	}

	if len(allPaths) == 0 {
		return nil
	}

	// Sort paths by length for stable prefix selection
	sort.Slice(allPaths, func(i, j int) bool {
		return len(allPaths[i]) < len(allPaths[j])
	})

	// Pick the prefix of paths that minimises total turns
	bestTurns := -1
	bestK := 1
	for i := 1; i <= len(allPaths); i++ {
		t := minTurnsForPaths(n.Ants, allPaths[:i])
		if bestTurns == -1 || t < bestTurns {
			bestTurns = t
			bestK = i
		}
	}

	return allPaths[:bestK]
}

// minTurnsForPaths computes the minimum turns to send `ants` ants
// through the given paths using the greedy optimal distribution.
func minTurnsForPaths(ants int, paths [][]string) int {
	counts := make([]int, len(paths))
	for i := 0; i < ants; i++ {
		best := 0
		bestT := turns(counts[0]+1, len(paths[0]))
		for j := 1; j < len(paths); j++ {
			t := turns(counts[j]+1, len(paths[j]))
			if t < bestT {
				bestT = t
				best = j
			}
		}
		counts[best]++
	}
	max := 0
	for j, c := range counts {
		t := turns(c, len(paths[j]))
		if t > max {
			max = t
		}
	}
	return max
}
