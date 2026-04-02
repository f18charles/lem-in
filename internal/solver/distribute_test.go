// internal/solver/distribute_test.go
package solver

import (
    "fmt"
    "strings"
    "testing"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/testutils"
)

func TestDistributeAnts(t *testing.T) {
    allResults := []testutils.TestResult{}
    
    fmt.Println("\n" + strings.Repeat("-", 60))
    fmt.Println("DISTRIBUTION ALGORITHM TESTS")
    fmt.Println(strings.Repeat("-", 60))
    
    // TEST 1: Equal length paths
    result1 := testutils.RunTest("Two equal length paths with 10 ants", func() (interface{}, error) {
        paths := CreateTestPaths([]int{5, 5}) // Both length 5
        dist := DistributeAnts(paths, 10)
        return dist, nil
    }, []int{5, 5})
    allResults = append(allResults, result1)
    
    // TEST 2: Different length paths
    result2 := testutils.RunTest("Two paths (lengths 3 and 7) with 10 ants", func() (interface{}, error) {
        paths := CreateTestPaths([]int{3, 7})
        dist := DistributeAnts(paths, 10)
        return dist, nil
    }, []int{7, 3}) // Shorter path gets more ants
    allResults = append(allResults, result2)
    
    // TEST 3: Three paths of varying lengths
    result3 := testutils.RunTestWithCustomCheck(
        "Three paths (lengths 2, 5, 9) with 15 ants",
        func() (interface{}, error) {
            paths := CreateTestPaths([]int{2, 5, 9})
            dist := DistributeAnts(paths, 15)
            return dist, nil
        },
        func(val interface{}) bool {
            dist, ok := val.([]int)
            if !ok {
                return false
            }
            // Shortest path should get most ants
            return dist[0] > dist[1] && dist[1] > dist[2]
        },
        "Shortest path should receive the most ants",
    )
    allResults = append(allResults, result3)
    
    // TEST 4: Single path
    result4 := testutils.RunTest("Single path with 5 ants", func() (interface{}, error) {
        paths := CreateTestPaths([]int{3})
        dist := DistributeAnts(paths, 5)
        return dist, nil
    }, []int{5})
    allResults = append(allResults, result4)
    
    // TEST 5: Zero ants
    result5 := testutils.RunTest("Zero ants on two paths", func() (interface{}, error) {
        paths := CreateTestPaths([]int{3, 4})
        dist := DistributeAnts(paths, 0)
        return dist, nil
    }, []int{0, 0})
    allResults = append(allResults, result5)
    
    // TEST 6: Many ants on paths with big length difference
    result6 := testutils.RunTestWithCustomCheck(
        "100 ants on paths lengths 1 and 100",
        func() (interface{}, error) {
            paths := CreateTestPaths([]int{1, 100})
            dist := DistributeAnts(paths, 100)
            return dist, nil
        },
        func(val interface{}) bool {
            dist, ok := val.([]int)
            if !ok {
                return false
            }
            // Very short path should get almost all ants
            return dist[0] > 90
        },
        "Extremely short path gets vast majority of ants",
    )
    allResults = append(allResults, result6)
    
    // TEST 7: Verify distribution optimality
    result7 := testutils.RunTestWithCustomCheck(
        "Verify optimal distribution (5 paths, 20 ants)",
        func() (interface{}, error) {
            paths := CreateTestPaths([]int{3, 4, 5, 6, 7})
            dist := DistributeAnts(paths, 20)
            
            // Calculate finish times
            finishTimes := make([]int, len(paths))
            for i := range paths {
                pathLen := len(paths[i]) - 1
                finishTimes[i] = pathLen + dist[i] - 1
                if dist[i] == 0 {
                    finishTimes[i] = 0
                }
            }
            
            // Find max finish time
            maxFinish := 0
            for _, ft := range finishTimes {
                if ft > maxFinish {
                    maxFinish = ft
                }
            }
            
            return maxFinish, nil
        },
        func(val interface{}) bool {
            maxFinish, ok := val.(int)
            if !ok {
                return false
            }
            // Optimal distribution should balance finish times
            return maxFinish < 12
        },
        "Distribution should balance finish times across paths",
    )
    allResults = append(allResults, result7)
    
    testutils.PrintTestSummary(allResults)
}

// Helper: Creates test paths with specified lengths
func CreateTestPaths(lengths []int) [][]*nest.Room {
    paths := make([][]*nest.Room, len(lengths))
    
    for i, length := range lengths {
        path := make([]*nest.Room, length+1) // +1 for start room
        for j := 0; j <= length; j++ {
            path[j] = &nest.Room{
                Name: fmt.Sprintf("path%d_room%d", i, j),
                X:    j,
                Y:    i,
            }
        }
        paths[i] = path
    }
    
    return paths
}