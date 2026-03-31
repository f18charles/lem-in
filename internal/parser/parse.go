package parser

import (
	_ "fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
	"os"
	"strconv"
	"strings"
)

func ParseInput(filename string) (*nest.Nest, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, errors.ParseFile
	}

	lines := strings.Split(string(data), "\n")

	ants, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return nil, errors.InvalidAntCount
	}

	n := nest.NewNest(ants, nil, nil)
	roomMap := map[string]*nest.Room{}

	var start_room *nest.Room
	var end_room *nest.Room

	nextIsStart := false
	nextIsEnd := false

	for _, w := range lines[1:] {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}

		if w == "##start" {
			nextIsStart = true
			nextIsEnd = false
			continue
		}

		if w == "##end" {
			nextIsEnd = true
			nextIsStart = false
			continue
		}

		if strings.HasPrefix(w, "#") {
			continue
		}

		if strings.Contains(w, "-") {
			parts := strings.Split(w, "-")

			r1 := roomMap[parts[0]]
			r2 := roomMap[parts[1]]

			if r1 == nil || r2 == nil {
				return nil, errors.InvalidTunnel
			}

			n.AddTunnel(r1.Name, r2)
			n.AddTunnel(r2.Name, r1)

			continue
		}

		// room
		parts := strings.Split(w, " ")
		if len(parts) != 3 {
			return nil, errors.InvalidRoom
		}

		x, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, errors.WrongCoordinates
		}

		y, err := strconv.Atoi(parts[2])
		if err != nil {
			return nil, errors.WrongCoordinates
		}

		room := n.AddRoom(parts[0], x, y)
		roomMap[parts[0]] = room

		if nextIsStart {
			start_room = room
			nextIsStart = false
		}

		if nextIsEnd {
			end_room = room
			nextIsEnd = false
		}
	}

	n.StartRoom = start_room
	n.EndRoom = end_room

	return n, nil
}
