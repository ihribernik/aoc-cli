package run

import (
	"errors"
	"fmt"
)

// ErrNotConfigured indicates that a required runner dependency is missing.
var ErrNotConfigured = errors.New("runner dependencies are not configured")

// ConfigurationError describes a missing dependency required to initialize a runner.
type ConfigurationError struct {
	Dependency string
	Err        error
}

func (e *ConfigurationError) Error() string {
	return fmt.Sprintf("initialize runner %s: %v", e.Dependency, e.Err)
}

func (e *ConfigurationError) Unwrap() error { return e.Err }

// SolverNotFoundError describes a missing solver for a year and day.
type SolverNotFoundError struct {
	Year int
	Day  int
}

func (e *SolverNotFoundError) Error() string {
	return fmt.Sprintf("cannot find a solution for year %d day %d", e.Year, e.Day)
}

// func (e *SolverNotFoundError) Is(target error) bool {
// 	return target == fmt.Errorf("sample") // TODO change this
// }

// GetInputError describes a failure to load puzzle input.
type GetInputError struct {
	Year int
	Day  int
	Err  error
}

func (e *GetInputError) Error() string {
	return fmt.Sprintf("get input for year %d day %d: %v", e.Year, e.Day, e.Err)
}

func (e *GetInputError) Unwrap() error { return e.Err }

// SolvePartError describes a failure while solving one puzzle part.
type SolvePartError struct {
	Part int
	Err  error
}

func (e *SolvePartError) Error() string {
	return fmt.Sprintf("solve part %d: %v", e.Part, e.Err)
}

func (e *SolvePartError) Unwrap() error { return e.Err }
