package common

import (
	"fmt"
	"os"
	"strings"
)

func ReadInput(fname string) ([]string, error) {
	stream, err := os.ReadFile(fname)
	if err != nil {
		return []string{}, fmt.Errorf("failed to open file: %w", err)
	}
	all := string(stream)
	input := strings.Split(all, "\n")
	return input, nil
}
