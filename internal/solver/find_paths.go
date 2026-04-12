package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"sort"
	"strings"
)

// edge represents a directed edge in the flow graph
type edge struct {
	to       int // destination node index
	rev      int // index of the reverse edge in the destination's edge list
	cap      int // remaining capacity
	origCap  int // original capacity (used to detect saturated edges)
}

// flowGraph is an adjacency-list graph used for max-flow computation
type flowGraph struct {
	nodeNames []string
	nameToIdx map[string]int
	adjList   [][]edge
}

func newFlowGraph() *flowGraph {
	return &flowGraph{nameToIdx: map[string]int{}}
}

// nodeIndex returns the index of a named node, creating it if it doesn't exist
func (g *flowGraph) nodeIndex(name string) int {
	if idx, exists := g.nameToIdx[name]; exists {
		return idx
	}
	idx := len(g.nodeNames)
	g.nameToIdx[name] = idx
	g.nodeNames = append(g.nodeNames, name)
	g.adjList = append(g.adjList, nil)
	return idx
}

// addEdge adds a forward edge with given capacity and a zero-capacity reverse edge
func (g *flowGraph) addEdge(fromName, toName string, capacity int) {
	u := g.nodeIndex(fromName)
	v := g.nodeIndex(toName)
	g.adjList[u] = append(g.adjList[u], edge{v, len(g.adjList[v]), capacity, capacity})
	g.adjList[v] = append(g.adjList[v], edge{u, len(g.adjList[u]) - 1, 0, 0})
}

// bfs finds an augmenting path from source to sink using breadth-first search.
// Returns the list of edge indices to follow, or nil if no path exists.
func (g *flowGraph) bfs(source, sink int) []int {
	// prevNode[i] = which node we came from to reach node i (-1 = unvisited)
	prevNode := make([]int, len(g.nodeNames))
	// prevEdgeIdx[i] = which edge index in prevNode[i]'s adj list led to node i
	prevEdgeIdx := make([]int, len(g.nodeNames))
	for i := range prevNode {
		prevNode[i] = -1
	}
	prevNode[source] = source
	queue := []int{source}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if current == sink {
			// Reconstruct the edge-index path from source to sink
			edgePath := []int{}
			for current != source {
				edgePath = append([]int{prevEdgeIdx[current]}, edgePath...)
				current = prevNode[current]
			}
			return edgePath
		}

		for edgeIdx, e := range g.adjList[current] {
			if prevNode[e.to] == -1 && e.cap > 0 {
				prevNode[e.to] = current
				prevEdgeIdx[e.to] = edgeIdx
				queue = append(queue, e.to)
			}
		}
	}
	return nil // no augmenting path found
}

// maxFlowCount returns the maximum number of vertex-disjoint paths
// from start to end using node-splitting Edmonds-Karp max-flow.
func maxFlowCount(n *nest.Nest) int {
	g := newFlowGraph()
	startName := n.StartRoom.Name
	endName := n.EndRoom.Name

	// Node-splitting: each interior room becomes "<name>_in" → "<name>_out"
	// to enforce vertex capacity = 1 (no two paths share the same room)
	outNode := func(name string) string {
		if name == startName || name == endName {
			return name
		}
		return name + "_out"
	}
	inNode := func(name string) string {
		if name == startName || name == endName {
			return name
		}
		return name + "_in"
	}

	// Add internal capacity-1 edges for each interior room
	sortedRooms := make([]*nest.Room, len(n.Rooms))
	copy(sortedRooms, n.Rooms)
	sort.Slice(sortedRooms, func(i, j int) bool {
		return sortedRooms[i].Name < sortedRooms[j].Name
	})
	for _, room := range sortedRooms {
		if room.Name == startName || room.Name == endName {
			continue
		}
		g.addEdge(inNode(room.Name), outNode(room.Name), 1)
	}

	// Add tunnel edges between the split node halves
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
		for _, neighbor := range sorted {
			g.addEdge(outNode(roomName), inNode(neighbor.Name), 1)
		}
	}

	sourceIdx := g.nodeIndex(startName)
	sinkIdx := g.nodeIndex(endName)

	// Augment until no path remains; flow count = number of paths found
	flowCount := 0
	for {
		edgePath := g.bfs(sourceIdx, sinkIdx)
		if edgePath == nil {
			break
		}
		flowCount++
		current := sourceIdx
		for _, edgeIdx := range edgePath {
			e := &g.adjList[current][edgeIdx]
			e.cap--
			g.adjList[e.to][e.rev].cap++
			current = e.to
		}
	}
	return flowCount
}

// bfsPath finds one shortest path from start to end in the nest,
// skipping any rooms listed in blockedRooms. Used as a utility in other callers.
func bfsPath(n *nest.Nest, blockedRooms map[string]bool) []string {
	startName := n.StartRoom.Name
	endName := n.EndRoom.Name

	visited := map[string]bool{startName: true}
	// Each queue entry is a full path slice so we can return it directly
	queue := [][]string{{startName}}

	// Return sorted neighbor names for deterministic BFS order
	sortedNeighbors := func(roomName string) []string {
		neighbors := n.Tunnels[roomName]
		names := make([]string, len(neighbors))
		for i, nb := range neighbors {
			names[i] = nb.Name
		}
		sort.Strings(names)
		return names
	}

	for len(queue) > 0 {
		currentPath := queue[0]
		queue = queue[1:]
		currentRoom := currentPath[len(currentPath)-1]

		if currentRoom == endName {
			return currentPath
		}

		for _, neighborName := range sortedNeighbors(currentRoom) {
			if visited[neighborName] {
				continue
			}
			// End room is never blocked; interior blocked rooms are skipped
			if neighborName != endName && blockedRooms[neighborName] {
				continue
			}
			visited[neighborName] = true
			extendedPath := make([]string, len(currentPath)+1)
			copy(extendedPath, currentPath)
			extendedPath[len(currentPath)] = neighborName
			queue = append(queue, extendedPath)
		}
	}
	return nil // no path to end
}

// FindPaths runs Edmonds-Karp max-flow on the node-split graph and returns
// the optimal subset of vertex-disjoint paths from start to end.
func FindPaths(n *nest.Nest) [][]string {
	g := newFlowGraph()
	startName := n.StartRoom.Name
	endName := n.EndRoom.Name

	outNode := func(name string) string {
		if name == startName || name == endName {
			return name
		}
		return name + "_out"
	}
	inNode := func(name string) string {
		if name == startName || name == endName {
			return name
		}
		return name + "_in"
	}

	// Build node-split interior room edges
	sortedRooms := make([]*nest.Room, len(n.Rooms))
	copy(sortedRooms, n.Rooms)
	sort.Slice(sortedRooms, func(i, j int) bool {
		return sortedRooms[i].Name < sortedRooms[j].Name
	})
	for _, room := range sortedRooms {
		if room.Name == startName || room.Name == endName {
			continue
		}
		g.addEdge(inNode(room.Name), outNode(room.Name), 1)
	}

	// Build tunnel edges between split node halves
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
		for _, neighbor := range sorted {
			g.addEdge(outNode(roomName), inNode(neighbor.Name), 1)
		}
	}

	sourceIdx := g.nodeIndex(startName)
	sinkIdx := g.nodeIndex(endName)

	// Run Edmonds-Karp max-flow to saturation
	for {
		edgePath := g.bfs(sourceIdx, sinkIdx)
		if edgePath == nil {
			break
		}
		current := sourceIdx
		for _, edgeIdx := range edgePath {
			e := &g.adjList[current][edgeIdx]
			e.cap--
			g.adjList[e.to][e.rev].cap++
			current = e.to
		}
	}

	// Track which edges have already been assigned to a traced path
	edgeUsed := make([][]bool, len(g.adjList))
	for i := range edgeUsed {
		edgeUsed[i] = make([]bool, len(g.adjList[i]))
	}

	allPaths := [][]string{}

	// Trace each flow unit from source to sink through saturated forward edges
	for {
		// Find the next unused saturated edge leaving the source
		startEdgeIdx := -1
		for edgeIdx := range g.adjList[sourceIdx] {
			e := g.adjList[sourceIdx][edgeIdx]
			if !edgeUsed[sourceIdx][edgeIdx] && e.origCap == 1 && e.cap == 0 {
				startEdgeIdx = edgeIdx
				break
			}
		}
		if startEdgeIdx == -1 {
			break // no more paths to trace
		}

		// Follow saturated edges from source to sink
		nodeSequence := []int{sourceIdx}
		edgeSequence := [][2]int{{sourceIdx, startEdgeIdx}}
		current := g.adjList[sourceIdx][startEdgeIdx].to
		nodeSequence = append(nodeSequence, current)

		for current != sinkIdx {
			moved := false
			for edgeIdx := range g.adjList[current] {
				e := g.adjList[current][edgeIdx]
				if !edgeUsed[current][edgeIdx] && e.origCap == 1 && e.cap == 0 {
					edgeSequence = append(edgeSequence, [2]int{current, edgeIdx})
					current = e.to
					nodeSequence = append(nodeSequence, current)
					moved = true
					break
				}
			}
			if !moved {
				break // shouldn't occur with valid flow
			}
		}

		if current != sinkIdx {
			break
		}

		// Mark all edges in this traced path as used
		for _, ep := range edgeSequence {
			edgeUsed[ep[0]][ep[1]] = true
		}

		// Collapse split node pairs (_in/_out) back into single room names
		roomPath := []string{}
		for _, nodeIdx := range nodeSequence {
			name := g.nodeNames[nodeIdx]
			if strings.HasSuffix(name, "_out") {
				continue // _out is the second half of the split; already captured via _in
			}
			if strings.HasSuffix(name, "_in") {
				name = name[:len(name)-3] // strip "_in" to get the real room name
			}
			roomPath = append(roomPath, name)
		}
		allPaths = append(allPaths, roomPath)
	}

	if len(allPaths) == 0 {
		return nil
	}

	// Sort by path length so shorter paths are considered first
	sort.Slice(allPaths, func(i, j int) bool {
		return len(allPaths[i]) < len(allPaths[j])
	})

	// Try adding paths one at a time; keep the count that yields the fewest turns
	bestTurnCount := -1
	bestPathCount := 1
	for k := 1; k <= len(allPaths); k++ {
		t := minTurnsForPaths(n.Ants, allPaths[:k])
		if bestTurnCount == -1 || t < bestTurnCount {
			bestTurnCount = t
			bestPathCount = k
		}
	}

	return allPaths[:bestPathCount]
}

// minTurnsForPaths returns the minimum number of turns to route `antCount` ants
// through the given paths using a greedy one-ant-at-a-time assignment.
func minTurnsForPaths(antCount int, paths [][]string) int {
	antsAssigned := make([]int, len(paths))

	// Assign each ant to whichever path gives the lowest projected turns
	for i := 0; i < antCount; i++ {
		bestPath := 0
		bestTurns := turns(antsAssigned[0]+1, len(paths[0]))
		for j := 1; j < len(paths); j++ {
			t := turns(antsAssigned[j]+1, len(paths[j]))
			if t < bestTurns {
				bestTurns = t
				bestPath = j
			}
		}
		antsAssigned[bestPath]++
	}

	// Total turns = the worst-case path after assignment
	maxTurns := 0
	for j, assigned := range antsAssigned {
		t := turns(assigned, len(paths[j]))
		if t > maxTurns {
			maxTurns = t
		}
	}
	return maxTurns
}
