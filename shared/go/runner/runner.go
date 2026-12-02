// Package runner is the command line shared by every year:
// each year only registers its days and calls Main.
package runner

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/LaJase/advent-of-code/shared/go/input"
)

// Solver solves one part of a puzzle.
type Solver func([]string) int

// Days maps a day number to its two parts.
type Days map[int][2]Solver

// Main parses the command line flags and runs the requested day.
func Main(days Days) {
	day := flag.Int("day", 0, "day to run (1-12)")
	part := flag.Int("part", 0, "part to run (1 or 2, 0 = both)")
	example := flag.Bool("example", false, "use days/dayXX/example.txt instead of the real input")
	path := flag.String("input", "", "explicit input file path (overrides -example)")
	flag.Parse()

	if *day < 1 || *day > 12 {
		fmt.Fprintln(os.Stderr, "missing or invalid -day (1-12)")
		flag.Usage()
		os.Exit(1)
	}

	if *path == "" {
		if *example {
			*path = fmt.Sprintf("days/day%02d/example.txt", *day)
		} else {
			*path = fmt.Sprintf("../puzzles/day%02d.txt", *day)
		}
	}

	if err := Run(days, *day, *part, *path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Run executes the given part (0 = both) of a day on the input at path.
func Run(days Days, day, part int, path string) error {
	parts, ok := days[day]
	if !ok {
		return fmt.Errorf("day %d is not registered", day)
	}

	lines, err := input.Lines(path)
	if err != nil {
		return err
	}

	fmt.Printf("Day %02d — %s\n", day, path)
	for i, solve := range parts {
		if part != 0 && part != i+1 {
			continue
		}
		start := time.Now()
		result := solve(lines)
		fmt.Printf("  Part %d: %d\t(%s)\n", i+1, result, time.Since(start))
	}
	return nil
}
