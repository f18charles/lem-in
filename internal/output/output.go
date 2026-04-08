package output

import (
	"fmt"
	"os"
)

func printFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return
	}
	fmt.Println(string(data))
}

func printOutput(moves []string) {
	for _, m := range moves {
		fmt.Println(m)
	}
}

func PrintSimulation(filename string, moves []string) {
	// printFile(filename)
	// fmt.Println()
	printOutput(moves)
}
