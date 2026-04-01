package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

func DistributeAnts(paths [][]*nest.Room, total_ants int) []int {
    num_paths := len(paths)
    if num_paths == 0 {
        return []int{}
    }

	ants_per_path := make([]int, num_paths)

	path_lengths := make([]int, num_paths)

	for i, path := range paths {
		path_lengths[i] = len(path)-1
	}

	for ant := 0; ant < total_ants; ant++ {
		best_path := 0
		best_cost := path_lengths[0] + ants_per_path[0]

		for i := 1; i < num_paths; i++ {
			cost := path_lengths[i] + ants_per_path[i]
			if cost < best_cost {
				best_cost = cost
				best_path = i
			}
		}

		ants_per_path[best_path]++
	}

	return ants_per_path
}