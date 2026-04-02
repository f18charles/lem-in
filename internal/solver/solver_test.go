// internal/solver/solver_test.go
package solver

import (
    "fmt"
    "strings"
    "testing"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/testutils"
)

func TestSolver(t *testing.T) {
    allResults := []testutils.TestResult{}
    
    // TEST 1: Simple straight line path
    fmt.Println("\n" + strings.Repeat("-", 60))
    result1 := testutils.RunTestWithCustomCheck(
        "Simple straight line path (start->A->B->end)",
        func() (interface{}, error) {
            n := createStraightLineNest(3, 3) // 3 ants, 3 rooms between start and end
            moves, err := AntMigration(n)
            return len(moves), err
        },
        func(val interface{}) bool {
            turns, ok := val.(int)
            if !ok {
                return false
            }
            // With 3 ants on a path of length 4, should take 6 turns
            return turns == 6
        },
        "Expected 6 turns for 3 ants on path length 4",
    )
    allResults = append(allResults, result1)
    
    // TEST 2: Two parallel paths
    result2 := testutils.RunTestWithCustomCheck(
        "Two parallel paths - should use both",
        func() (interface{}, error) {
            n := createParallelPathsNest(5)
            moves, err := AntMigration(n)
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
            // Should be less than using single path
            return turns < 9 // Single path would take 9 turns
        },
        "Using both paths should be faster than single path",
    )
    allResults = append(allResults, result2)
    
    // TEST 3: No path to end
    result3 := testutils.RunTest("No path from start to end", func() (interface{}, error) {
        n := nest.NewNest(3, nil, nil)
        start := n.AddRoom("start", 0, 0)
        roomA := n.AddRoom("A", 1, 0)
        end := n.AddRoom("end", 2, 0)
        n.StartRoom = start
        n.EndRoom = end
        
        // Only connect start to A, but not A to end
        n.AddTunnel("start", roomA)
        
        _, err := AntMigration(n)
        return err, nil
    }, errors.NoPathsFound)
    allResults = append(allResults, result3)
    
    // TEST 4: Single ant
    result4 := testutils.RunTestWithCustomCheck(
        "Single ant movement",
        func() (interface{}, error) {
            n := createStraightLineNest(1, 2)
            moves, err := AntMigration(n)
            if err != nil {
                return nil, err
            }
            if len(moves) == 0 {
                return "", nil
            }
            return moves[0], nil
        },
        func(val interface{}) bool {
            moveStr, ok := val.(string)
            if !ok {
                return false
            }
            return strings.Contains(moveStr, "L1-") && strings.Count(moveStr, " ") == 0
        },
        "Single ant should make one move per turn",
    )
    allResults = append(allResults, result4)
    
    // TEST 5: Many ants on single path
    result5 := testutils.RunTestWithCustomCheck(
        "10 ants on single path of length 3",
        func() (interface{}, error) {
            n := createStraightLineNest(10, 2)
            moves, err := AntMigration(n)
            if err != nil {
                return nil, err
            }
            // Formula: length + ants - 1 = 3 + 10 - 1 = 12 turns
            return len(moves), nil
        },
        func(val interface{}) bool {
            turns, ok := val.(int)
            if !ok {
                return false
            }
            expected := 12 // 3 moves per ant + 9 additional ants
            return turns == expected
        },
        "Expected 12 turns for 10 ants on path length 3",
    )
    allResults = append(allResults, result5)
    
    // TEST 6: Ants distribute evenly across paths
    result6 := testutils.RunTestWithCustomCheck(
        "Ant distribution across multiple paths",
        func() (interface{}, error) {
            n := createParallelPathsNest(10)
            allPaths := FindAllPaths(n)
            dist := DistributeAnts(allPaths, 10)
            return dist, nil
        },
        func(val interface{}) bool {
            dist, ok := val.([]int)
            if !ok {
                return false
            }
            // Should have ants on both paths
            return dist[0] > 0 && dist[1] > 0
        },
        "Both paths should receive ants",
    )
    allResults = append(allResults, result6)
    
    // TEST 7: Edge-disjoint path finding
    result7 := testutils.RunTestWithCustomCheck(
        "Find edge-disjoint paths (can share rooms)",
        func() (interface{}, error) {
            n := createSharedRoomNest()
            paths := FindAllPaths(n)
            return len(paths), nil
        },
        func(val interface{}) bool {
            numPaths, ok := val.(int)
            if !ok {
                return false
            }
            // Should find at least 2 edge-disjoint paths
            return numPaths >= 2
        },
        "Should find multiple edge-disjoint paths",
    )
    allResults = append(allResults, result7)
    
    // TEST 8: No ants (edge case)
    result8 := testutils.RunTest("Zero ants", func() (interface{}, error) {
        n := nest.NewNest(0, nil, nil)
        start := n.AddRoom("start", 0, 0)
        end := n.AddRoom("end", 1, 1)
        n.StartRoom = start
        n.EndRoom = end
        n.AddTunnel("start", end)
        
        moves, err := AntMigration(n)
        if err != nil {
            return nil, err
        }
        return len(moves), nil
    }, 0)
    allResults = append(allResults, result8)
    
    // TEST 9: Complex diamond shape
    result9 := testutils.RunTestWithCustomCheck(
        "Diamond shape network (start->A/B->C->end)",
        func() (interface{}, error) {
            n := createDiamondNest(6)
            moves, err := AntMigration(n)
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
            // Should be optimal (< using just one path)
            return turns < 10
        },
        "Diamond shape should allow parallel movement",
    )
    allResults = append(allResults, result9)
    
    // TEST 10: Validate move format
    result10 := testutils.RunTestWithCustomCheck(
        "Move format validation (L#-roomname)",
        func() (interface{}, error) {
            n := createStraightLineNest(2, 1)
            moves, err := AntMigration(n)
            if err != nil {
                return nil, err
            }
            if len(moves) == 0 {
                return "", nil
            }
            return moves[0], nil
        },
        func(val interface{}) bool {
            moveStr, ok := val.(string)
            if !ok {
                return false
            }
            // Check format: L1-roomname or L1-roomname L2-roomname
            parts := strings.Split(moveStr, " ")
            for _, part := range parts {
                if !strings.HasPrefix(part, "L") {
                    return false
                }
                if !strings.Contains(part, "-") {
                    return false
                }
            }
            return true
        },
        "Moves should follow format: L#-roomname",
    )
    allResults = append(allResults, result10)
    
    // TEST 11: Bottleneck scenario
    result11 := testutils.RunTestWithCustomCheck(
        "Bottleneck: single tunnel between two areas",
        func() (interface{}, error) {
            n := createBottleneckNest(8)
            moves, err := AntMigration(n)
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
            // Bottleneck forces sequential movement
            return turns >= 8
        },
        "Bottleneck should increase total turns",
    )
    allResults = append(allResults, result11)
    
    // TEST 12: Large number of ants
    result12 := testutils.RunTestWithCustomCheck(
        "100 ants on network with 3 paths",
        func() (interface{}, error) {
            n := createThreePathNest(100)
            moves, err := AntMigration(n)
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
            // Should be reasonable (not astronomically large)
            return turns < 50
        },
        "Large ant count should still complete in reasonable time",
    )
    allResults = append(allResults, result12)
    
    testutils.PrintTestSummary(allResults)
}

// Helper function: Creates straight line nest
func createStraightLineNest(ants int, roomsBetween int) *nest.Nest {
    n := nest.NewNest(ants, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    var prevRoom = start
    
    for i := 1; i <= roomsBetween; i++ {
        roomName := fmt.Sprintf("room%d", i)
        newRoom := n.AddRoom(roomName, i, 0)
        n.AddTunnel(prevRoom.Name, newRoom)
        prevRoom = newRoom
    }
    
    end := n.AddRoom("end", roomsBetween+1, 0)
    n.AddTunnel(prevRoom.Name, end)
    
    n.StartRoom = start
    n.EndRoom = end
    
    return n
}

// Helper function: Creates two parallel paths
func createParallelPathsNest(ants int) *nest.Nest {
    n := nest.NewNest(ants, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    a1 := n.AddRoom("A1", 1, 1)
    a2 := n.AddRoom("A2", 2, 1)
    b1 := n.AddRoom("B1", 1, -1)
    b2 := n.AddRoom("B2", 2, -1)
    end := n.AddRoom("end", 3, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    // Path 1: start -> A1 -> A2 -> end
    n.AddTunnel("start", a1)
    n.AddTunnel("A1", a2)
    n.AddTunnel("A2", end)
    
    // Path 2: start -> B1 -> B2 -> end
    n.AddTunnel("start", b1)
    n.AddTunnel("B1", b2)
    n.AddTunnel("B2", end)
    
    return n
}

// Helper function: Creates nest where paths can share rooms
func createSharedRoomNest() *nest.Nest {
    n := nest.NewNest(5, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    hub := n.AddRoom("hub", 1, 0)
    a := n.AddRoom("A", 2, 1)
    b := n.AddRoom("B", 2, -1)
    end := n.AddRoom("end", 3, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    n.AddTunnel("start", hub)
    n.AddTunnel("hub", a)
    n.AddTunnel("hub", b)
    n.AddTunnel("a", end)
    n.AddTunnel("b", end)
    
    return n
}

// Helper function: Creates diamond shape network
func createDiamondNest(ants int) *nest.Nest {
    n := nest.NewNest(ants, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    top := n.AddRoom("top", 1, 1)
    bottom := n.AddRoom("bottom", 1, -1)
    middle := n.AddRoom("middle", 2, 0)
    end := n.AddRoom("end", 3, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    n.AddTunnel("start", top)
    n.AddTunnel("start", bottom)
    n.AddTunnel("top", middle)
    n.AddTunnel("bottom", middle)
    n.AddTunnel("middle", end)
    
    return n
}

// Helper function: Creates bottleneck (single tunnel connecting two halves)
func createBottleneckNest(ants int) *nest.Nest {
    n := nest.NewNest(ants, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    left1 := n.AddRoom("left1", 1, 1)
    left2 := n.AddRoom("left2", 1, -1)
    bridge := n.AddRoom("bridge", 2, 0)
    right1 := n.AddRoom("right1", 3, 1)
    right2 := n.AddRoom("right2", 3, -1)
    end := n.AddRoom("end", 4, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    // Left side
    n.AddTunnel("start", left1)
    n.AddTunnel("start", left2)
    n.AddTunnel("left1", bridge)
    n.AddTunnel("left2", bridge)
    
    // Bottleneck (only one connection)
    n.AddTunnel("bridge", right1)
    
    // Right side
    n.AddTunnel("right1", right2)
    n.AddTunnel("right1", end)
    n.AddTunnel("right2", end)
    
    return n
}

// Helper function: Creates three parallel paths
func createThreePathNest(ants int) *nest.Nest {
    n := nest.NewNest(ants, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    end := n.AddRoom("end", 4, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    // Create three parallel paths of different lengths
    for path := 1; path <= 3; path++ {
        y := path - 2 // -1, 0, 1
        prev := start
        
        for i := 1; i <= path+1; i++ {
            roomName := fmt.Sprintf("P%d_R%d", path, i)
            room := n.AddRoom(roomName, i, y)
            n.AddTunnel(prev.Name, room)
            prev = room
        }
        
        n.AddTunnel(prev.Name, end)
    }
    
    return n
}