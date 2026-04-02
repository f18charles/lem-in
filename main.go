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
	if len(os.Args[1:]) != 1 {
		fmt.Println(errors.FileMissing)
		return
	}
	filename := os.Args[1]

	n, err := parser.ParseInput(filename)
	if err != nil {
		fmt.Println(err)
		return
	}
	migrated, err := solver.AntMigration(n)
	if err != nil {
		fmt.Println(err)
		return
	}

	output.PrintSimulation(filename, migrated)
}
