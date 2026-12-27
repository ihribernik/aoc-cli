package y2024

import "github.com/ihribernik/aoc-cli/internal/puzzle"

func newInputError(day int, line int, input string, err error) error {
	return &puzzle.InputError{Year: 2024, Day: day, Line: line, Input: input, Err: err}
}
