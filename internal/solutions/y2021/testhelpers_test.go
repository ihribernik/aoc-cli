package y2021_test

import (
	"testing"

	"github.com/ihribernik/aoc-cli/internal/registry"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2021"
)

const testYear = 2021

func mustSolver(t *testing.T, day int) registry.Solver {
	t.Helper()

	reg := registry.NewRegistry()
	if err := y2021.Register(reg); err != nil {
		t.Fatalf("failed to load registry for the year %d, err: %v", testYear, err)
	}

	solver, ok := reg.GetSolver(testYear, day)
	if !ok {
		t.Fatalf("failed to get solver for year %d day %d", testYear, day)
	}

	return solver
}
