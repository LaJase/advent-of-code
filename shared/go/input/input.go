// Package input reads puzzle inputs.
package input

import (
	"fmt"
	"os"
	"strings"
)

// Lines reads the file at path and returns its lines,
// without the trailing empty line.
func Lines(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("load input %q: %w", path, err)
	}
	content := strings.TrimRight(string(data), "\n")
	if content == "" {
		return []string{}, nil
	}
	return strings.Split(content, "\n"), nil
}

// MustLines is Lines for tests: it panics on error.
func MustLines(path string) []string {
	lines, err := Lines(path)
	if err != nil {
		panic(err)
	}
	return lines
}
