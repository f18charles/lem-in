package main

import (
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/output"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/parser"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/solver"
)

func main() {
	filename := "internal/test/sample.txt"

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
