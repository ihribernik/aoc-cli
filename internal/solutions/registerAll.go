package solutions

import (
	"fmt"

	"github.com/ihribernik/aoc-cli/internal/registry"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2015"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2016"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2017"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2018"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2019"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2020"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2021"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2022"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2023"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2024"
	"github.com/ihribernik/aoc-cli/internal/solutions/y2025"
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
		{2016, y2016.Register},
		{2017, y2017.Register},
		{2018, y2018.Register},
		{2019, y2019.Register},
		{2020, y2020.Register},
		{2021, y2021.Register},
		{2022, y2022.Register},
		{2023, y2023.Register},
		{2024, y2024.Register},
		{2025, y2025.Register},
	}

	for _, entry := range registrations {
		if err := entry.register(r); err != nil {
			return fmt.Errorf("register year %d: %w", entry.year, err)
		}
	}

	return nil
}
