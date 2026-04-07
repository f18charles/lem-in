package main

import (
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/output"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/parser"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/solver"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println(errors.FileMissing)
		return
	}

	n, err := parser.ParseInput(os.Args[1])
	if err != nil {
		fmt.Println(err)
		return
	}

	migrated, err := solver.AntMigration(n)
	if err != nil {
		fmt.Println(err)
		return
	}

	output.PrintSimulation(os.Args[1], migrated)
}
