// Package runner is the command line shared by every year:
// each year only registers its days and calls Main.
package runner

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"time"

	"github.com/LaJase/advent-of-code/shared/go/input"
)

// Solver solves one part of a puzzle.
type Solver func([]string) string

// Days maps a day number to its two parts.
type Days map[int][2]Solver

// Main parses the command line flags and runs the requested day, or every
// registered day with -all.
func Main(days Days) {
	day := flag.Int("day", 0, "day to run (1-12)")
	all := flag.Bool("all", false, "run every registered day (ignores -day)")
	part := flag.Int("part", 0, "part to run (1 or 2, 0 = both)")
	example := flag.Bool("example", false, "use days/dayXX/example.txt instead of the real input")
	path := flag.String("input", "", "explicit input file path (overrides -example, not allowed with -all)")
	flag.Parse()

	if *all {
		if *path != "" {
			fmt.Fprintln(os.Stderr, "-input cannot be used with -all")
			os.Exit(1)
		}
		if !RunAll(days, *part, *example) {
			os.Exit(1)
		}
		return
	}

	if *day < 1 || *day > 12 {
		fmt.Fprintln(os.Stderr, "missing or invalid -day (1-12)")
		flag.Usage()
		os.Exit(1)
	}

	if *path == "" {
		*path = inputPath(*day, *example)
	}

	if err := Run(days, *day, *part, *path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// RunAll runs every registered day in order. A failing day is reported
// and the others still run; it returns false if any day failed.
func RunAll(days Days, part int, example bool) bool {
	start := time.Now()
	ok := true
	for _, day := range slices.Sorted(maps.Keys(days)) {
		if err := Run(days, day, part, inputPath(day, example)); err != nil {
			fmt.Fprintf(os.Stderr, "Day %02d — %v\n", day, err)
			ok = false
		}
	}
	fmt.Printf("Total: %s\n", time.Since(start))
	return ok
}

// inputPath returns the default input path of a day, relative to the year's go folder.
func inputPath(day int, example bool) string {
	if example {
		return fmt.Sprintf("days/day%02d/example.txt", day)
	}
	return fmt.Sprintf("../puzzles/day%02d.txt", day)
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
		fmt.Printf("  Part %d: %s\t(%s)\n", i+1, result, time.Since(start))
	}
	return nil
}
