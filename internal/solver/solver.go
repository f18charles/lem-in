// internal/solver/solver.go
package solver

import (
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/nest"
	"learn.zone01kisumu.ke/git/fcharles/lem-in/internal/utils/errors"
)

// AntMigration - CLEANED UP (no debug prints)
func AntMigration(n *nest.Nest) ([]string, error) {
	// Find all paths
	paths := FindPaths(n)

	if len(paths) == 0 {
		return nil, errors.NoPathsFound
	}

	// Simulate
	moves := SimulateMigration(n, paths)

	return moves, nil
}
