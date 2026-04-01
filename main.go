package main

import (
	"fmt"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/parser"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/solver"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/output"
)

func main() {
	filename := "internal/test/sample.txt"
	
	n, err := parser.ParseInput(filename)
	if err != nil {
		fmt.Println(err)
	}
	
	output.PrintFile(filename)
	solver.AntMigration(n)

}
