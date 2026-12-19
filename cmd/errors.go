package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/ihribernik/aoc-cli/internal/inputs"
	runusecase "github.com/ihribernik/aoc-cli/internal/run"
)

type cliError struct {
	message string
	cause   error
}

func (e cliError) Error() string { return e.message }

func (e cliError) Unwrap() error { return e.cause }

func newCLIError(message string, cause error) error {
	return cliError{message: message, cause: cause}
}

func mapStartupError(err error) error {
	return newCLIError("cannot initialize application", err)
}

func mapInputError(inputErr *runusecase.GetInputError, err error) error {
	switch {
	case errors.Is(inputErr, inputs.ErrEmptyInput):
		return newCLIError(
			fmt.Sprintf("input file is empty for year %d day %02d; download the puzzle input from Advent of Code", inputErr.Year, inputErr.Day),
			err,
		)
	case errors.Is(inputErr, os.ErrNotExist):
		return newCLIError(
			fmt.Sprintf("input file not found for year %d day %02d", inputErr.Year, inputErr.Day),
			err,
		)

	default:
		return newCLIError(
			fmt.Sprintf("cannot load input for year %d day %02d", inputErr.Year, inputErr.Day),
			err,
		)
	}
}

func mapRunError(year int, day int, err error) error {
	var (
		solverErr *runusecase.SolverNotFoundError
		inputErr  *runusecase.GetInputError
		solveErr  *runusecase.SolvePartError
	)

	switch {
	case errors.As(err, &solverErr):
		return newCLIError(
			fmt.Sprintf("no solver registered for year %d day %02d", solverErr.Year, solverErr.Day),
			err,
		)

	case errors.As(err, &inputErr):
		return mapInputError(inputErr, err)

	case errors.As(err, &solveErr):
		return newCLIError(fmt.Sprintf("failed while solving part %d", solveErr.Part), err)

	default:
		return newCLIError(fmt.Sprintf("run failed for year %d day %02d", year, day), err)
	}
}
