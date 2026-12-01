// Package pkg holds the shared helpers used by every day.
package pkg

import (
	"fmt"
	"os"
	"strings"
)

// LoadInputLines reads the file at path and returns its lines,
// without the trailing empty line.
func LoadInputLines(path string) ([]string, error) {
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

// MustLoadInputLines is LoadInputLines for tests: it panics on error.
func MustLoadInputLines(path string) []string {
	lines, err := LoadInputLines(path)
	if err != nil {
		panic(err)
	}
	return lines
}
