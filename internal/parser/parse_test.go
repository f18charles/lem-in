// internal/parser/parser_test.go
package parser

import (
    "fmt"
    "os"
    "strings"
    "testing"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/testutils"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
)

func TestParser(t *testing.T) {
    allResults := []testutils.TestResult{}
    
    // TEST 1: Basic valid input
    fmt.Println("\n" + strings.Repeat("-", 60))
    result1 := testutils.RunTest("Basic valid input with 3 ants", func() (interface{}, error) {
        content := `3
##start
A 0 0
B 1 1
##end
C 2 2
A-B
B-C
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        nest, err := ParseInput(tmpFile)
        if err != nil {
            return nil, err
        }
        
        return fmt.Sprintf("Ants=%d,Start=%s,End=%s,Rooms=%d,Tunnels=%d",
            nest.Ants, nest.StartRoom.Name, nest.EndRoom.Name, len(nest.Rooms), len(nest.Tunnels)), nil
    }, "Ants=3,Start=A,End=C,Rooms=3,Tunnels=3")
    allResults = append(allResults, result1)
    
    // TEST 2: Input with comments
    result2 := testutils.RunTest("Input with comment lines", func() (interface{}, error) {
        content := `5
# This is a comment
##start
start 0 0
# Another comment
room1 1 1
##end
end 2 2
start-room1
room1-end
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        nest, err := ParseInput(tmpFile)
        if err != nil {
            return nil, err
        }
        
        return fmt.Sprintf("Ants=%d,Start=%s,End=%s,Rooms=%d",
            nest.Ants, nest.StartRoom.Name, nest.EndRoom.Name, len(nest.Rooms)), nil
    }, "Ants=5,Start=start,End=end,Rooms=3")
    allResults = append(allResults, result2)
    
    // TEST 3: Invalid ant count (non-numeric)
    result3 := testutils.RunTest("Invalid ant count (non-numeric)", func() (interface{}, error) {
        content := `abc
##start
A 0 0
##end
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.InvalidAntCount, nil
    }, true)
    allResults = append(allResults, result3)
    
    // TEST 4: No start room
    result4 := testutils.RunTest("Missing start room", func() (interface{}, error) {
        content := `3
A 0 0
##end
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.StartRoomUnknown, nil
    }, true)
    allResults = append(allResults, result4)
    
    // TEST 5: No end room
    result5 := testutils.RunTest("Missing end room", func() (interface{}, error) {
        content := `3
##start
A 0 0
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.EndRoomUnknown, nil
    }, true)
    allResults = append(allResults, result5)
    
    // TEST 6: Duplicate start room
    result6 := testutils.RunTest("Duplicate start room markers", func() (interface{}, error) {
        content := `3
##start
##start
A 0 0
##end
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err != nil, nil
    }, true)
    allResults = append(allResults, result6)
    
    // TEST 7: Duplicate end room
    result7 := testutils.RunTest("Duplicate end room markers", func() (interface{}, error) {
        content := `3
##start
A 0 0
##end
##end
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err != nil, nil
    }, true)
    allResults = append(allResults, result7)
    
    // TEST 8: Duplicate room names
    result8 := testutils.RunTest("Duplicate room names", func() (interface{}, error) {
        content := `3
##start
A 0 0
A 1 1
##end
B 2 2
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.DuplicateRoomName, nil
    }, true)
    allResults = append(allResults, result8)
    
    // TEST 9: Duplicate coordinates
    result9 := testutils.RunTest("Duplicate coordinates", func() (interface{}, error) {
        content := `3
##start
A 0 0
B 0 0
##end
C 1 1
A-B
B-C
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.DuplicateCoordinates, nil
    }, true)
    allResults = append(allResults, result9)
    
    // TEST 10: Room name starting with L (invalid)
    result10 := testutils.RunTest("Room name starting with L (invalid)", func() (interface{}, error) {
        content := `3
##start
Lroom 0 0
##end
B 1 1
Lroom-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.WrongRoomName, nil
    }, true)
    allResults = append(allResults, result10)
    
    // TEST 11: Invalid coordinates (non-integer)
    result11 := testutils.RunTest("Invalid coordinates (non-integer)", func() (interface{}, error) {
        content := `3
##start
A x y
##end
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.WrongCoordinates, nil
    }, true)
    allResults = append(allResults, result11)
    
    // TEST 12: Self-loop tunnel
    result12 := testutils.RunTest("Self-loop tunnel (A-A)", func() (interface{}, error) {
        content := `3
##start
A 0 0
##end
B 1 1
A-A
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.CycleRoomLink, nil
    }, true)
    allResults = append(allResults, result12)
    
    // TEST 13: Tunnel to non-existent room
    result13 := testutils.RunTest("Tunnel to non-existent room", func() (interface{}, error) {
        content := `3
##start
A 0 0
##end
B 1 1
A-C
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.TunnelDoesNotExist, nil
    }, true)
    allResults = append(allResults, result13)
    
    // TEST 14: Duplicate tunnel
    result14 := testutils.RunTest("Duplicate tunnel", func() (interface{}, error) {
        content := `3
##start
A 0 0
B 1 1
##end
C 2 2
A-B
A-B
B-C
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.DuplicateTunnel, nil
    }, true)
    allResults = append(allResults, result14)
    
    // TEST 15: Invalid tunnel format
    result15 := testutils.RunTest("Invalid tunnel format", func() (interface{}, error) {
        content := `3
##start
A 0 0
B 1 1
##end
C 2 2
A--B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.InvalidTunnel, nil
    }, true)
    allResults = append(allResults, result15)
    
    // TEST 16: Invalid room format (less than 3 parts)
    result16 := testutils.RunTest("Invalid room format (less than 3 parts)", func() (interface{}, error) {
        content := `3
##start
A 0
##end
B 1 1
A-B
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.InvalidRoom, nil
    }, true)
    allResults = append(allResults, result16)
    
    // TEST 17: Mixed order (rooms after tunnels are ignored)
    result17 := testutils.RunTest("Mixed order (rooms after tunnels)", func() (interface{}, error) {
        content := `3
##start
A 0 0
B 1 1
A-B
##end
C 2 2
B-C
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        nest, err := ParseInput(tmpFile)
        if err != nil {
            return nil, err
        }
        
        return fmt.Sprintf("Start=%s,End=%s,Rooms=%d", 
            nest.StartRoom.Name, nest.EndRoom.Name, len(nest.Rooms)), nil
    }, "Start=A,End=C,Rooms=3")
    allResults = append(allResults, result17)
    
    // TEST 18: Empty file
    result18 := testutils.RunTest("Empty file", func() (interface{}, error) {
        tmpFile, err := testutils.CreateTempFile("")
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err != nil, nil
    }, true)
    allResults = append(allResults, result18)
    
    // TEST 19: Only ants, no rooms
    result19 := testutils.RunTest("Only ants, no rooms", func() (interface{}, error) {
        content := `5`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        _, err = ParseInput(tmpFile)
        return err == errors.StartRoomUnknown, nil
    }, true)
    allResults = append(allResults, result19)
    
    // TEST 20: Complex graph with multiple paths
    result20 := testutils.RunTest("Complex graph with multiple paths", func() (interface{}, error) {
        content := `10
##start
start 0 0
A 1 0
B 1 1
C 2 0
D 2 1
E 3 0
##end
end 4 0
start-A
start-B
A-C
B-D
C-E
D-E
C-end
E-end
`
        tmpFile, err := testutils.CreateTempFile(content)
        if err != nil {
            return nil, err
        }
        defer os.Remove(tmpFile)
        
        nest, err := ParseInput(tmpFile)
        if err != nil {
            return nil, err
        }

        total_connections := 0
        for _, connection := range nest.Tunnels {
            total_connections += len(connection)
        }
        
        return fmt.Sprintf("Ants=%d,Rooms=%d,Connections=%d", 
            nest.Ants, len(nest.Rooms), total_connections), nil
    }, "Ants=10,Rooms=7,Connections=16")
    allResults = append(allResults, result20)
    
    // Print final summary
    testutils.PrintTestSummary(allResults)
}