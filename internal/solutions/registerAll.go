package solutions

import (
	"fmt"

	"github.com/ihribernik/aoc-cli/internal/registry"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2015"
)

// RegisterAll registers every available solver.
func RegisterAll(r registry.Registry) error {
	if r == nil {
		return registry.ErrNilRegistry
	}

	registrations := []struct {
		year     int
		register func(registry.Registry) error
	}{
		{2015, y2015.Register},
	}

	for _, entry := range registrations {
		if err := entry.register(r); err != nil {
			return fmt.Errorf("register year 2015: %w", err)
		}
	}

	return nil
}
