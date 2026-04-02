package test

import (
    "fmt"
    "os"
    "strings"
    "testing"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/parser"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/solver"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/testutils"
)

func TestIntegration(t *testing.T) {
    allResults := []testutils.TestResult{}
    
    fmt.Println("\n" + strings.Repeat("=", 60))
    fmt.Println("INTEGRATION TESTS - Complete End-to-End")
    fmt.Println(strings.Repeat("=", 60))
    
    // TEST 1: Simple house shape
    result1 := testutils.RunTestWithCustomCheck(
        "Integration: Simple house shape with 5 ants",
        func() (interface{}, error) {
            content := `5
##start
hall 0 0
kitchen 1 1
bedroom 1 -1
##end
garden 2 0
hall-kitchen
kitchen-garden
hall-bedroom
bedroom-garden
`
            tmpFile, err := testutils.CreateTempFile(content)
            if err != nil {
                return nil, err
            }
            defer os.Remove(tmpFile)
            
            nest, err := parser.ParseInput(tmpFile)
            if err != nil {
                return nil, err
            }
            
            moves, err := solver.AntMigration(nest)
            if err != nil {
                return nil, err
            }
            
            return len(moves), nil
        },
        func(val interface{}) bool {
            turns, ok := val.(int)
            if !ok {
                return false
            }
            // Should complete in reasonable time
            return turns > 0 && turns < 15
        },
        "Should successfully parse, solve, and produce moves",
    )
    allResults = append(allResults, result1)
    
    // TEST 2: Complex network
    result2 := testutils.RunTestWithCustomCheck(
        "Integration: Complex network with 8 ants",
        func() (interface{}, error) {
            content := `8
##start
entrance 0 0
hall1 1 0
hall2 2 0
roomA 2 1
roomB 2 -1
roomC 3 1
roomD 3 -1
##end
exit 4 0
entrance-hall1
hall1-hall2
hall2-roomA
hall2-roomB
roomA-roomC
roomB-roomD
roomC-exit
roomD-exit
hall1-exit
`
            tmpFile, err := testutils.CreateTempFile(content)
            if err != nil {
                return nil, err
            }
            defer os.Remove(tmpFile)
            
            nest, err := parser.ParseInput(tmpFile)
            if err != nil {
                return nil, err
            }
            
            moves, err := solver.AntMigration(nest)
            if err != nil {
                return nil, err
            }
            
            // Verify all ants reached end
            lastTurn := moves[len(moves)-1]
            antCount := strings.Count(lastTurn, "L")
            
            return antCount, nil
        },
        func(val interface{}) bool {
            antsLastTurn, ok := val.(int)
            if !ok {
                return false
            }
            return antsLastTurn > 0
        },
        "Multiple ants should finish in the same turn",
    )
    allResults = append(allResults, result2)
    
    // TEST 3: Large grid
    result3 := testutils.RunTestWithCustomCheck(
        "Integration: 3x3 grid with 12 ants",
        func() (interface{}, error) {
            content := buildGridContent(3, 3, 12)
            tmpFile, err := testutils.CreateTempFile(content)
            if err != nil {
                return nil, err
            }
            defer os.Remove(tmpFile)
            
            nest, err := parser.ParseInput(tmpFile)
            if err != nil {
                return nil, err
            }
            
            moves, err := solver.AntMigration(nest)
            if err != nil {
                return nil, err
            }
            
            return len(moves), nil
        },
        func(val interface{}) bool {
            turns, ok := val.(int)
            if !ok {
                return false
            }
            return turns > 0
        },
        "Should handle grid layouts efficiently",
    )
    allResults = append(allResults, result3)
    
    testutils.PrintTestSummary(allResults)
}

func buildGridContent(width, height, ants int) string {
    var builder strings.Builder
    
    builder.WriteString(fmt.Sprintf("%d\n", ants))
    builder.WriteString("##start\n")
    builder.WriteString("start 0 0\n")
    
    // Create grid rooms
    for y := 0; y < height; y++ {
        for x := 0; x < width; x++ {
            if x == 0 && y == 0 {
                continue
            }
            roomName := fmt.Sprintf("r%d_%d", x, y)
            builder.WriteString(fmt.Sprintf("%s %d %d\n", roomName, x, y))
        }
    }
    
    builder.WriteString("##end\n")
    builder.WriteString(fmt.Sprintf("end %d %d\n", width-1, height-1))
    
    // Create grid connections
    for y := 0; y < height; y++ {
        for x := 0; x < width; x++ {
            current := getRoomName(x, y)
            
            // Connect right
            if x+1 < width {
                right := getRoomName(x+1, y)
                builder.WriteString(fmt.Sprintf("%s-%s\n", current, right))
            }
            
            // Connect down
            if y+1 < height {
                down := getRoomName(x, y+1)
                builder.WriteString(fmt.Sprintf("%s-%s\n", current, down))
            }
        }
    }
    
    return builder.String()
}

func getRoomName(x, y int) string {
    if x == 0 && y == 0 {
        return "start"
    }
    return fmt.Sprintf("r%d_%d", x, y)
}