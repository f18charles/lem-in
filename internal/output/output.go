package output

import (
	"fmt"
	"os"
)

func PrintFile(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return
	}
	fmt.Println(string(data))
}

func PrintOutput() {}