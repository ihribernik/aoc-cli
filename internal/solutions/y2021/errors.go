package y2021

import "github.com/ihribernik/aoc-cli/internal/puzzle"

func newInputError(day int, line int, input string, err error) error {
	return &puzzle.InputError{Year: 2021, Day: day, Line: line, Input: input, Err: err}
}
