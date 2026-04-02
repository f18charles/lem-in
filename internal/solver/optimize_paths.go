package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

func SelectBestPaths(all_paths [][]*nest.Room, ants int) [][]*nest.Room {
	if len(all_paths) == 0 {
		return [][]*nest.Room{}
	}

	best_paths := [][]*nest.Room{all_paths[0]}
	best_turns := estimateTurns(best_paths, ants)

	consecutive_worse := 0
	const max_worse = 3

	for num_paths := 1; num_paths <= len(all_paths); num_paths++ {
		test_paths := all_paths[:num_paths]
		turns := estimateTurns(test_paths, ants)

		if turns < best_turns {
			best_paths = test_paths
			best_turns = turns
			consecutive_worse = 0
		} else {
			consecutive_worse++
			if consecutive_worse >= max_worse {
				break
			}
		}
	}

	return best_paths
}

func estimateTurns(paths [][]*nest.Room, ants int) int {
	if len(paths) == 0 {
		return 999999
	}

	ants_per_path := DistributeAnts(paths, ants)

	max_finish_time := 0

	for i, path := range paths {
		path_length := len(path) - 1

		ants_in_path := ants_per_path[i]

		if ants_in_path == 0 {
			continue
		}

		finish_time := path_length + ants_in_path - 1

		if finish_time > max_finish_time {
			max_finish_time = finish_time
		}
	}

	return max_finish_time
}
