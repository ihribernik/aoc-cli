package y2015

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Day02 struct{}

func (d Day02) SolvePart1(input []string) (int, error) {
	result := 0

	for i, val := range input {
		l, w, h, err := parseDimensions(val)
		if err != nil {
			return 0, newInputError(2, i+1, val, err)
		}

		areas := []int{l * w, w * h, h * l}
		areaTotal := 2 * (areas[0] + areas[1] + areas[2])
		extraPaper := slices.Min(areas)
		resultArea := areaTotal + extraPaper
		result += resultArea
	}
	return result, nil
}

func (d Day02) SolvePart2(input []string) (int, error) {
	result := 0

	for i, val := range input {
		l, w, h, err := parseDimensions(val)
		if err != nil {
			return 0, newInputError(2, i+1, val, err)
		}
		numbers := []int{l, w, h}
		slices.Sort(numbers)
		min1 := numbers[0]
		min2 := numbers[1]
		wrapFeet := min1 + min1 + min2 + min2
		bowFeet := l * w * h
		totalFeet := wrapFeet + bowFeet
		result += totalFeet
	}

	return result, nil
}

func parseDimensions(input string) (length, width, height int, err error) {
	parts := strings.Split(input, "x")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("invalid box format %q: expected LxWxH", input)
	}

	length, err = strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid length %q: %w", parts[0], err)
	}
	width, err = strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid width %q: %w", parts[1], err)
	}
	height, err = strconv.Atoi(parts[2])
	if err != nil {
		return 0, 0, 0, fmt.Errorf("invalid height %q: %w", parts[2], err)
	}

	return length, width, height, nil
}
