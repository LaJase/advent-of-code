package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/LaJase/advent-of-code/2026/go/pkg"
)

func main() {
	day := flag.Int("day", 0, "day to run (1-12)")
	part := flag.Int("part", 0, "part to run (1 or 2, 0 = both)")
	example := flag.Bool("example", false, "use days/dayXX/example.txt instead of the real input")
	input := flag.String("input", "", "explicit input file path (overrides -example)")
	flag.Parse()

	if *day < 1 || *day > 12 {
		fmt.Fprintln(os.Stderr, "missing or invalid -day (1-12)")
		flag.Usage()
		os.Exit(1)
	}

	path := *input
	if path == "" {
		if *example {
			path = fmt.Sprintf("days/day%02d/example.txt", *day)
		} else {
			path = fmt.Sprintf("../puzzles/day%02d.txt", *day)
		}
	}

	if err := pkg.Run(*day, *part, path); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
