package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"strconv"
	"fmt"
	"strings"
)

func AntMigration(n *nest.Nest) {
	// path := FindShortestPath(n)

	// if path == nil {
	// 	return
	// }

	// simulate(n, path)
}

func simulate(n *nest.Nest, path []*nest.Room) {
	positions := make([]int, n.Ants) // index in path
	finished := 0
	turn := 1

	for finished < n.Ants {
		occupied := map[int]bool{}
		moves := []string{}

		for i := 0; i < n.Ants; i++ {
			if positions[i] == len(path)-1 {
				continue
			}

			nextPos := positions[i] + 1

			// check if room is free
			if nextPos != len(path)-1 && occupied[nextPos] {
				continue
			}

			positions[i] = nextPos
			occupied[nextPos] = true

			roomName := path[nextPos].Name
			move := "L" + strconv.Itoa(i+1) + "-" + roomName
			moves = append(moves, move)

			if nextPos == len(path)-1 {
				finished++
			}
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}

		turn++
	}
}