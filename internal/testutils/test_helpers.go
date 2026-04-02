package testutils

import (
    "fmt"
    "os"
    "strings"
    "learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
)

// TestResult holds the result of a single test
type TestResult struct {
    Name     string
    Passed   bool
    Output   string
    Expected string
    Actual   string
    Error    error
}

// RunTest runs a single test and prints formatted output
func RunTest(name string, testFunc func() (interface{}, error), expected interface{}) TestResult {
    result := TestResult{Name: name}
    
    actual, err := testFunc()
    result.Error = err
    
    if err != nil {
        result.Output = fmt.Sprintf("❌ FAILED: %s\n   Error: %v", name, err)
        result.Passed = false
    } else {
        actualStr := fmt.Sprintf("%v", actual)
        expectedStr := fmt.Sprintf("%v", expected)
        result.Actual = actualStr
        result.Expected = expectedStr
        
        if actualStr == expectedStr {
            result.Output = fmt.Sprintf("✅ PASSED: %s", name)
            result.Passed = true
        } else {
            result.Output = fmt.Sprintf("❌ FAILED: %s\n   Expected: %s\n   Got: %s", 
                name, expectedStr, actualStr)
            result.Passed = false
        }
    }
    
    fmt.Println(result.Output)
    return result
}

// RunTestWithCustomCheck runs a test with custom validation function
func RunTestWithCustomCheck(name string, testFunc func() (interface{}, error), check func(interface{}) bool, description string) TestResult {
    result := TestResult{Name: name}
    
    actual, err := testFunc()
    result.Error = err
    
    if err != nil {
        result.Output = fmt.Sprintf("❌ FAILED: %s\n   Error: %v", name, err)
        result.Passed = false
    } else {
        if check(actual) {
            result.Output = fmt.Sprintf("✅ PASSED: %s\n   %s", name, description)
            result.Passed = true
        } else {
            result.Output = fmt.Sprintf("❌ FAILED: %s\n   %s\n   Got: %v", name, description, actual)
            result.Passed = false
        }
    }
    
    fmt.Println(result.Output)
    return result
}

// CreateTempFile creates a temporary file with given content
func CreateTempFile(content string) (string, error) {
    tmpFile, err := os.CreateTemp("", "lem_in_test_*.txt")
    if err != nil {
        return "", err
    }
    
    _, err = tmpFile.WriteString(content)
    if err != nil {
        tmpFile.Close()
        return "", err
    }
    
    tmpFile.Close()
    return tmpFile.Name(), nil
}

// CreateSimpleNest creates a basic test nest
func CreateSimpleNest() *nest.Nest {
    n := nest.NewNest(3, nil, nil)
    
    start := n.AddRoom("start", 0, 0)
    roomA := n.AddRoom("A", 1, 0)
    roomB := n.AddRoom("B", 2, 0)
    end := n.AddRoom("end", 3, 0)
    
    n.StartRoom = start
    n.EndRoom = end
    
    n.AddTunnel("start", roomA)
    n.AddTunnel("A", roomB)
    n.AddTunnel("B", end)
    
    return n
}



// PrintTestSummary prints a summary of all test results
func PrintTestSummary(results []TestResult) {
    fmt.Println("\n" + strings.Repeat("=", 60))
    fmt.Println("TEST SUMMARY")
    fmt.Println(strings.Repeat("=", 60))
    
    passed := 0
    failed := 0
    
    for _, result := range results {
        if result.Passed {
            passed++
        } else {
            failed++
            fmt.Printf("\n%s\n", result.Output)
        }
    }
    
    fmt.Printf("\nTotal: %d | ✅ Passed: %d | ❌ Failed: %d\n", len(results), passed, failed)
    
    if failed == 0 {
        fmt.Println("\n🎉 ALL TESTS PASSED! 🎉")
    } else {
        fmt.Printf("\n⚠️  %d TESTS FAILED ⚠️\n", failed)
    }
}