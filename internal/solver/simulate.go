// simulate.go
package solver

import (
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"strings"
)

func SimulateMigration(n *nest.Nest, paths [][]string) []string {
	type Ant struct {
		path_index int
		step       int
	}

	total_moves := []string{}
	ants_per_path := make([]int, len(paths))
	for i := 0; i < n.Ants; i++ {
		best := 0
		best_turns := turns(ants_per_path[0]+1, len(paths[0]))
		for j := 1; j < len(paths); j++ {
			t := turns(ants_per_path[j]+1, len(paths[j]))
			if t < best_turns {
				best_turns = t
				best = j
			}
		}
		ants_per_path[best]++
	}

	ants := make([]Ant, n.Ants)
	antID := 0
	for p, count := range ants_per_path {
		for i := 0; i < count; i++ {
			ants[antID] = Ant{path_index: p, step: 0}
			antID++
		}
	}

	done := 0
	for done < n.Ants {
		moves := []string{}
		occupiedRooms := map[string]bool{}

		for i := range ants {
			path := paths[ants[i].path_index]
			if ants[i].step >= len(path)-1 {
				continue
			}

			next := path[ants[i].step+1]

			// Allow move if: tunnel not used AND (room is end OR room is free)
			if next == n.EndRoom.Name || !occupiedRooms[next] {
				occupiedRooms[next] = true
				ants[i].step++
				moves = append(moves, fmt.Sprintf("L%d-%s", i+1, next))
				if next == n.EndRoom.Name {
					done++
				}
			}
		}

		if len(moves) > 0 {
			total_moves = append(total_moves, strings.Join(moves, " "))
		}
	}
	return total_moves
}

func turns(ants, pathLen int) int {
	return ants + pathLen - 1
}
