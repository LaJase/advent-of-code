// Package day08 solves https://adventofcode.com/2026/day/8
package day08

import (
	"fmt"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

type state struct {
	seed   string
	start  int
	lenght int
}

func parseInput(input []string) state {
	return state{
		seed:   input[0][6:],
		start:  cast.ToInt(input[1][16:]),
		lenght: cast.ToInt(input[2][17:]),
	}
}

func reverseString(s string) string {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) int {
	result := 0

	s := parseInput(input)
	line := s.seed

	pos := 0
	for {
		line = line + reverseString(line[pos:2*pos+1])
		if len(line) > s.start+s.lenght {
			break
		}
		pos++
	}

	fmt.Println(line[s.start-1 : s.start+s.lenght-1])
	return result
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) int {
	result := 0

	s := parseInput(input)
	fmt.Println(s)
	line := s.seed
	n := 100_000_000_000_000

	res := ""
	for letter := range s.lenght {
		source := s.start + n + letter
		for {
			pas, fin := compute(len(line), source)
			source = pas + (fin - source)

			if source <= len(line) {
				res = res + string(line[source-1])
				break
			}
		}
	}

	fmt.Println(res)

	return result
}

func compute(start, from int) (int, int) {
	iterations := 1
	res := 0
	for {
		l := start + sumFirstN(iterations)
		if l >= from {
			res = l
			break
		}
		iterations++
	}

	return iterations, res
}

func sumFirstN(n int) int {
	return n * (n + 1) / 2
}
