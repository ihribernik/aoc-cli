package inputs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func Read(year, day int) ([]string, error) {
	path := filepath.Join(
		"input",
		strconv.Itoa(year),
		fmt.Sprintf("day%02d.txt", day),
	)

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	content := strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(data))
	content = strings.TrimRight(content, "\n")

	if content == "" {
		return nil, ErrEmptyInput
	}

	return strings.Split(content, "\n"), nil
}
