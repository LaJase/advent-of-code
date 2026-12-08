// Package day04 solves https://adventofcode.com/2026/day/4
package day04

import (
	"strconv"
	"strings"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	result := 0

	for _, line := range input {
		result += solveLine(line)
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	return strconv.Itoa(solveLine(strings.Join(input, "")))
}

type known struct {
	gap   int
	color byte
}

func solveLine(line string) int {
	colors := make([]known, 0, len(line))
	prev := 0
	for i := range len(line) {
		if line[i] != '?' {
			colors = append(colors, known{i - prev, line[i]})
			prev = i
		}
	}

	groups := make([]byte, len(line))

boucleLong:
	for long := 1; long <= len(line); long++ {
		clear(groups[:long])

		g := 0
		for _, k := range colors {
			g += k.gap
			for g >= long {
				g -= long
			}
			if groups[g] == 0 {
				groups[g] = k.color
			} else if groups[g] != k.color {
				continue boucleLong
			}
		}

		return long
	}

	return 0
}
