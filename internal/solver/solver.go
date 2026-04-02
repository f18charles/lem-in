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

	ants_per_path := DistributeAnts(paths, n.Ants)

	moves := simulatePaths(paths, ants_per_path)

	return moves, nil
}

func simulatePaths(paths [][]*nest.Room, app []int) []string {
	type AntState struct {
        pathIndex int
        position  int
    }
    
    antCount := 0
    for _, count := range app {
        antCount += count
    }
    
    ants := make([]AntState, antCount)
    
    // Assign ants to paths
    antID := 0
    for pathIndex, count := range app {
        for i := 0; i < count; i++ {
            ants[antID] = AntState{
                pathIndex: pathIndex,
                position:  0,
            }
            antID++
        }
    }
    
    finished := 0
    var allMoves []string  // Collect all moves here

	for finished < antCount {
        occupied := make([]map[int]int, len(paths))
        for i := range occupied {
            occupied[i] = make(map[int]int)
        }
        
        // Mark current positions
        for antID, ant := range ants {
            if ant.position > 0 && ant.position < len(paths[ant.pathIndex])-1 {
                occupied[ant.pathIndex][ant.position] = antID
            }
        }
        
        turnMoves := []string{}  // Moves for this turn
        
        // Try to move each ant
        for antID := range ants {
            ant := &ants[antID]
            path := paths[ant.pathIndex]
            
            if ant.position == len(path)-1 {
                continue
            }
            
            nextPos := ant.position + 1
            
            // Check if blocked
            if nextPos < len(path)-1 {
                if _, isOccupied := occupied[ant.pathIndex][nextPos]; isOccupied {
                    continue
                }
            }
            
            // Move the ant
            ant.position = nextPos
            occupied[ant.pathIndex][nextPos] = antID
            
            roomName := path[nextPos].Name
            move := "L" + strconv.Itoa(antID+1) + "-" + roomName
            turnMoves = append(turnMoves, move)
            
            if nextPos == len(path)-1 {
                finished++
            }
        }
        
        // Add this turn's moves as a single line
        if len(turnMoves) > 0 {
            allMoves = append(allMoves, strings.Join(turnMoves, " "))
        }
    }

	return allMoves
}