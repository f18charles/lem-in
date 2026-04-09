package parser

import (
	"bufio"
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
	"os"
	"strconv"
	"strings"
)

func ParseInput(filename string) (*nest.Nest, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(errors.FileError)
	}
	defer file.Close()

	lines := []string{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) == 0 {
		return nil, fmt.Errorf("%v", errors.FileEmpty)
	}
	ants, err := strconv.Atoi(lines[0])
	if err != nil {
		return nil, fmt.Errorf("%v", errors.InvalidAntCount)
	}
	if ants <= 0 {
		return nil, fmt.Errorf("%v", errors.NoAntCount)
	}

	n := &nest.Nest{Ants: ants, Tunnels: make(map[string][]*nest.Room)}
	room_map := make(map[string]*nest.Room)
	cood_map := make(map[[2]int]bool)

	nextIsStart := false
	nextIsEnd := false

	for _, line := range lines {
		if line == "" || (strings.HasPrefix(line, "#") && line != "##start" && line != "##end") {
			continue
		}

		if line == "##start" {
			nextIsStart = true
			continue
		}

		if line == "##end" {
			nextIsEnd = true
			continue
		}

		if strings.Contains(line, "-") && !strings.HasPrefix(line, "L") {
			parts := strings.Split(line, "-")
			if len(parts) == 2 {
				a, b := room_map[parts[0]], room_map[parts[1]]
				if a == b {
					return nil, fmt.Errorf("%v, %v-%v", errors.CycleRoomLink, a.Name, b.Name)
				}
				if a == nil || b == nil {
					return nil, fmt.Errorf("%v", errors.TunnelDoesNotExist)
				}
				n.AddTunnel(a.Name, b)
				n.AddTunnel(b.Name, a)
			}
			continue
		}

		parts := strings.Fields(line)
		if len(parts) == 3 {
			x, xerr := strconv.Atoi(parts[1])
			y, yerr := strconv.Atoi(parts[2])
			if xerr != nil || yerr != nil {
				return nil, fmt.Errorf("%v", errors.WrongCoordinates)
			}
			if strings.HasPrefix(parts[0], "L") || strings.HasPrefix(parts[0], "#") {
				return nil, fmt.Errorf("%v", errors.WrongRoomName)
			}
			if _, exists := room_map[parts[0]]; exists {
				return nil, fmt.Errorf("%v", errors.DuplicateRoomName)
			}
			if cood_map[[2]int{x,y}] {
				return nil, fmt.Errorf("%v",errors.DuplicateCoordinates)
			}
			
			room := &nest.Room{Name: parts[0], X: x, Y: y}
			n.Rooms = append(n.Rooms, room)
			room_map[room.Name] = room
			cood_map[[2]int{x,y}] = true

			if nextIsStart {
				if n.StartRoom != nil {
					return nil, fmt.Errorf("%v", errors.StartRoomDuplicate)
				}
				n.StartRoom = room
				nextIsStart = false
			} else if nextIsEnd {
				if n.EndRoom != nil {
					return nil, fmt.Errorf("%v", errors.EndRoomDuplicate)
				}
				n.EndRoom = room
				nextIsEnd = false
			}
		}
	}

	if n.StartRoom == nil {
		return nil, fmt.Errorf("%v", errors.StartRoomUnknown)
	}
	if n.EndRoom == nil {
		return nil, fmt.Errorf("%v", errors.EndRoomUnknown)
	}

	return n, nil
}
