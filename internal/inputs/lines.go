package inputs

import "strings"

func ParseBy(input, separator string) []string {
	inputVars := strings.Split(input, separator)
	return inputVars
}
