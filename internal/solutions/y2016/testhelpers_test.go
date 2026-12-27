package y2016_test

import (
	"testing"

	"github.com/ihribernik/aoc-cli/internal/registry"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2016"
)

const testYear = 2016

func mustSolver(t *testing.T, day int) registry.Solver {
	t.Helper()

	reg := registry.NewRegistry()
	if err := y2016.Register(reg); err != nil {
		t.Fatalf("failed to load registry for the year %d, err: %v", testYear, err)
	}

	solver, ok := reg.GetSolver(testYear, day)
	if !ok {
		t.Fatalf("failed to get solver for year %d day %d", testYear, day)
	}

	return solver
}
