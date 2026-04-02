package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
	"strconv"
	"strings"
)

func AntMigration(n *nest.Nest) ([]string, error) {
	paths := FindAllPaths(n)

	if len(paths) == 0 {
		return nil, errors.NoPathsFound
	}

	selected_paths := SelectBestPaths(paths, n.Ants)

	ants_per_path := DistributeAnts(selected_paths, n.Ants)

	moves := simulatePaths(selected_paths, ants_per_path)

	return moves, nil
}

func simulatePaths(paths [][]*nest.Room, ants_per_path []int) []string {
	type AntState struct {
		pathIndex int
		position  int
		antID     int
	}

	antCount := 0
	for _, count := range ants_per_path {
		antCount += count
	}

	ants := make([]AntState, antCount)

	// Assign ants to paths
	antIDCurr := 0
	for pathIndex, num_ants_on_path := range ants_per_path {
		for i := 0; i < num_ants_on_path; i++ {
			ants[antIDCurr] = AntState{
				pathIndex: pathIndex,
				position:  0,
				antID: antIDCurr,
			}
			antIDCurr++
		}
	}

	finished := 0
	var allMoves []string // Collect all moves here

	for finished < antCount {
		occupied_rooms := make(map[string]bool)
		// Mark current positions
		for _, ant := range ants {
			path := paths[ant.pathIndex]
		
			if ant.position == 0 || ant.position == len(path)-1 {
				continue
			}

			room_name := path[ant.position].Name
			occupied_rooms[room_name] = true
		}

		turn_moves := []string{} // Moves for this turn

		// Try to move each ant
		for i := range ants {
			ant := &ants[i]
			path := paths[ant.pathIndex]

			if ant.position == len(path)-1 {
				continue
			}

			next_pos := ant.position + 1
			next_room_name := path[next_pos].Name

			is_end := (next_pos == len(path)-1)

			// Check if blocked
			if !is_end && occupied_rooms[next_room_name] {
				continue
			}

			// Move the ant
			ant.position = next_pos

			occupied_rooms[next_room_name] = true

			move := "L" + strconv.Itoa(ant.antID+1) + "-" + next_room_name
			turn_moves = append(turn_moves, move)

			if next_pos == len(path)-1 {
				finished++
			}
		}

		// Add this turn's moves as a single line
		if len(turn_moves) > 0 {
			turns_output := strings.Join(turn_moves, " ")
			allMoves = append(allMoves, turns_output)
		}
	}

	return allMoves
}
