package pkg

import (
	"fmt"
	"time"

	"github.com/LaJase/advent-of-code/2026/go/days/day01"
	// "github.com/LaJase/advent-of-code/2026/go/days/day02"
	// "github.com/LaJase/advent-of-code/2026/go/days/day03"
	// "github.com/LaJase/advent-of-code/2026/go/days/day04"
	// "github.com/LaJase/advent-of-code/2026/go/days/day05"
	// "github.com/LaJase/advent-of-code/2026/go/days/day06"
	// "github.com/LaJase/advent-of-code/2026/go/days/day07"
	// "github.com/LaJase/advent-of-code/2026/go/days/day08"
	// "github.com/LaJase/advent-of-code/2026/go/days/day09"
	// "github.com/LaJase/advent-of-code/2026/go/days/day10"
	// "github.com/LaJase/advent-of-code/2026/go/days/day11"
	// "github.com/LaJase/advent-of-code/2026/go/days/day12"
)

type solver func([]string) int

var days = map[int][2]solver{
	1: {day01.Part1, day01.Part2},
	// 2:  {day02.Part1, day02.Part2},
	// 3:  {day03.Part1, day03.Part2},
	// 4:  {day04.Part1, day04.Part2},
	// 5:  {day05.Part1, day05.Part2},
	// 6:  {day06.Part1, day06.Part2},
	// 7:  {day07.Part1, day07.Part2},
	// 8:  {day08.Part1, day08.Part2},
	// 9:  {day09.Part1, day09.Part2},
	// 10: {day10.Part1, day10.Part2},
	// 11: {day11.Part1, day11.Part2},
	// 12: {day12.Part1, day12.Part2},
}

// Run executes the given part (0 = both) of a day on the input at path.
func Run(day, part int, path string) error {
	parts, ok := days[day]
	if !ok {
		return fmt.Errorf("day %d is not registered", day)
	}

	input, err := LoadInputLines(path)
	if err != nil {
		return err
	}

	fmt.Printf("Day %02d — %s\n", day, path)
	for i, solve := range parts {
		if part != 0 && part != i+1 {
			continue
		}
		start := time.Now()
		result := solve(input)
		fmt.Printf("  Part %d: %d\t(%s)\n", i+1, result, time.Since(start))
	}
	return nil
}
