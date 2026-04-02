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

	if len(data) == 0 {
		return nil, errors.FileEmpty
	}
	lines := strings.Split(string(data), "\n")

	ants, err := strconv.Atoi(strings.TrimSpace(lines[0]))
	if err != nil {
		return nil, errors.InvalidAntCount
	}

	n := nest.NewNest(ants, nil, nil)
	roomMap := map[string]*nest.Room{}
	coordMap := map[string]bool{}
	edgeMap := map[string]bool{}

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
			if nextIsStart || nextIsEnd {
				return nil, errors.InvalidRoom
			}
			nextIsStart = true
			continue
		}

		if w == "##end" {
			if nextIsStart || nextIsEnd {
				return nil, errors.InvalidRoom
			}
			nextIsEnd = true
			continue
		}

		if strings.HasPrefix(w, "#") {
			continue
		}

		if strings.Contains(w, "-") {
			parts := strings.Split(w, "-")
			if len(parts) != 2 {
				return nil, errors.InvalidTunnel
			}

			if parts[0] == parts[1] {
				return nil, errors.CycleRoomLink
			}

			r1 := roomMap[parts[0]]
			r2 := roomMap[parts[1]]

			if r1 == nil || r2 == nil {
				return nil, errors.TunnelDoesNotExist
			}

			edgeKey := parts[0] + "-" + parts[1]
			reverseKey := parts[1] + "-" + parts[0]

			if edgeMap[edgeKey] || edgeMap[reverseKey] {
				return nil, errors.DuplicateTunnel
			}

			edgeMap[edgeKey] = true

			n.AddTunnel(r1.Name, r2)
			n.AddTunnel(r2.Name, r1)

			continue
		}

		// room
		parts := strings.Fields(w)
		if len(parts) != 3 {
			return nil, errors.InvalidRoom
		}

		if strings.HasPrefix(parts[0], "L") || strings.HasPrefix(parts[0], "#") {
			return nil, errors.WrongRoomName
		}

		if _, exists := roomMap[parts[0]]; exists {
			return nil, errors.DuplicateRoomName
		}

		x, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, errors.WrongCoordinates
		}

		y, err := strconv.Atoi(parts[2])
		if err != nil {
			return nil, errors.WrongCoordinates
		}

		key := parts[1] + "," + parts[2]
		if coordMap[key] {
			return nil, errors.DuplicateCoordinates
		}
		coordMap[key] = true

		room := n.AddRoom(parts[0], x, y)
		roomMap[parts[0]] = room

		if nextIsStart {
			if start_room != nil {
				return nil, errors.StartRoomDuplicate
			}
			start_room = room
			nextIsStart = false
		}

		if nextIsEnd {
			if end_room != nil {
				return nil, errors.EndRoomDuplicate
			}
			end_room = room
			nextIsEnd = false
		}
	}

	n.StartRoom = start_room
	if n.StartRoom == nil {
		return nil, errors.StartRoomUnknown
	}
	n.EndRoom = end_room
	if n.EndRoom == nil {
		return nil, errors.EndRoomUnknown
	}

	return n, nil
}
