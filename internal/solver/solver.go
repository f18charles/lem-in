package solver

import (
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
	"strconv"
	"strings"
)

func AntMigration(n *nest.Nest) ([]string, error) {
	paths := FindAllPaths(n)

	fmt.Printf("DEBUG: Found %d paths\n", len(paths))
	for i, path := range paths {
		fmt.Printf("  Path %d: length=%d\n", i, len(path))
	}

	if len(paths) == 0 {
		return nil, errors.NoPathsFound
	}

	selected_paths := SelectBestPaths(paths, n.Ants)

	fmt.Printf("DEBUG: Selected %d paths\n", len(selected_paths))
	for i, path := range selected_paths {
		fmt.Printf("  Selected Path %d: length=%d\n", i, len(path))
	}

	ants_per_path := DistributeAnts(selected_paths, n.Ants)

	fmt.Printf("DEBUG: Distribution: %v\n", ants_per_path)
	fmt.Printf("DEBUG: Total ants: %d\n", n.Ants)

	moves := simulatePaths(selected_paths, ants_per_path) // ← Make sure this is selected_paths!

	return moves, nil
}

// internal/solver/solver.go - UPDATED WITH SAFETY CHECKS

func simulatePaths(paths [][]*nest.Room, ants_per_path []int) []string {
	type AntState struct {
		pathIndex int
		position  int
		antID     int
	}

	// SAFETY CHECK 1: Validate inputs
	if len(paths) == 0 {
		return []string{}
	}

	if len(paths) != len(ants_per_path) {
		// This should never happen, but if it does, we'll know
		panic(fmt.Sprintf("Path mismatch: %d paths but %d distribution values",
			len(paths), len(ants_per_path)))
	}

	antCount := 0
	for _, count := range ants_per_path {
		antCount += count
	}

	if antCount == 0 {
		return []string{}
	}

	ants := make([]AntState, antCount)

	// Assign ants to paths
	antIDCurr := 0
	for pathIndex, num_ants_on_path := range ants_per_path {
		for i := 0; i < num_ants_on_path; i++ {
			ants[antIDCurr] = AntState{
				pathIndex: pathIndex,
				position:  0,
				antID:     antIDCurr,
			}
			antIDCurr++
		}
	}

	finished := 0
	var allMoves []string

	for finished < antCount {
		occupied_rooms := make(map[string]bool)

		// Mark current positions
		for _, ant := range ants {
			// SAFETY CHECK 2: Validate path index
			if ant.pathIndex >= len(paths) {
				panic(fmt.Sprintf("Invalid pathIndex %d for ant %d (only %d paths)",
					ant.pathIndex, ant.antID, len(paths)))
			}

			path := paths[ant.pathIndex]

			// SAFETY CHECK 3: Validate path length
			if len(path) == 0 {
				panic(fmt.Sprintf("Empty path at index %d", ant.pathIndex))
			}

			if ant.position == 0 || ant.position == len(path)-1 {
				continue
			}

			room_name := path[ant.position].Name
			occupied_rooms[room_name] = true
		}

		turn_moves := []string{}

		// Try to move each ant
		for i := range ants {
			ant := &ants[i]

			// SAFETY CHECK 4: Validate before accessing path
			if ant.pathIndex >= len(paths) {
				continue // Skip invalid ant
			}

			path := paths[ant.pathIndex]

			if len(path) == 0 {
				continue // Skip empty path
			}

			if ant.position == len(path)-1 {
				continue
			}

			next_pos := ant.position + 1

			// SAFETY CHECK 5: Validate position
			if next_pos >= len(path) {
				continue // Skip invalid position
			}

			next_room_name := path[next_pos].Name // ← Line 82 - now safe!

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
