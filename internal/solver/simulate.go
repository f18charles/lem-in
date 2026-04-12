package solver

import (
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"strings"
)

// SimulateMigration runs the ant simulation and returns one string per turn,
// each containing space-separated "L<id>-<room>" move tokens.
func SimulateMigration(n *nest.Nest, paths [][]string) []string {
	// antState tracks which path an ant is on and how far along it has stepped
	type antState struct {
		pathIndex int
		step      int
	}

	allTurnLines := []string{}

	// Greedily distribute ants across paths to minimise total turns
	antsOnPath := make([]int, len(paths))
	for i := 0; i < n.Ants; i++ {
		bestPath := 0
		bestTurnCount := turns(antsOnPath[0]+1, len(paths[0]))
		for j := 1; j < len(paths); j++ {
			t := turns(antsOnPath[j]+1, len(paths[j]))
			if t < bestTurnCount {
				bestTurnCount = t
				bestPath = j
			}
		}
		antsOnPath[bestPath]++
	}

	// Assign each ant its starting path in the order paths were distributed
	ants := make([]antState, n.Ants)
	antIndex := 0
	for pathIdx, antCount := range antsOnPath {
		for i := 0; i < antCount; i++ {
			ants[antIndex] = antState{pathIndex: pathIdx, step: 0}
			antIndex++
		}
	}

	// Advance ants turn by turn until every ant has reached the end room
	finishedAnts := 0
	for finishedAnts < n.Ants {
		turnMoves := []string{}

		// Prevent two ants occupying the same intermediate room in one turn
		occupiedRooms := map[string]bool{}
		// Prevent two ants using the same tunnel in the same direction in one turn
		usedTunnels := map[string]bool{}

		for i := range ants {
			path := paths[ants[i].pathIndex]

			// Skip ants that have already reached the end of their path
			if ants[i].step >= len(path)-1 {
				continue
			}

			currentRoom := path[ants[i].step]
			nextRoom := path[ants[i].step+1]
			tunnelKey := currentRoom + "-" + nextRoom

			// Block if this tunnel is already being used this turn
			if usedTunnels[tunnelKey] {
				continue
			}

			// Block if next room is occupied (end room is exempt — multiple ants may finish there)
			if nextRoom != n.EndRoom.Name && occupiedRooms[nextRoom] {
				continue
			}

			// Commit the move
			occupiedRooms[nextRoom] = true
			usedTunnels[tunnelKey] = true
			ants[i].step++
			turnMoves = append(turnMoves, fmt.Sprintf("L%d-%s", i+1, nextRoom))

			if nextRoom == n.EndRoom.Name {
				finishedAnts++
			}
		}

		// Only record turns that had at least one move
		if len(turnMoves) > 0 {
			allTurnLines = append(allTurnLines, strings.Join(turnMoves, " "))
		}
	}

	return allTurnLines
}

// turns calculates how many turns it takes for `antCount` ants
// to clear a path of length `pathLen` (standard pipeline formula).
func turns(antCount, pathLen int) int {
	return antCount + pathLen - 1
}
