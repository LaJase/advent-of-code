// Package day02 solves https://adventofcode.com/2026/day/2
package day02

import (
	"strconv"
	"strings"
)

// waypoints lists the positions of the circuit, in travel order.
const waypoints = "roygbv"

func index(r rune) int {
	return strings.IndexRune(waypoints, r)
}

func dist(from, to int) int {
	n := len(waypoints)
	return (to-from+n-1)%n + 1
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	result, actual := 0, 0

	for _, r := range input[0] {
		target := index(r)
		if target == -1 {
			continue
		}
		result += dist(actual, target)
		actual = target
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	var counts [len(waypoints)]int

	for _, r := range input[0] {
		if idx := index(r); idx != -1 {
			counts[idx]++
		}
	}

	result, actual := 0, 0
	step := func(target int) {
		c := counts[target]
		if c == 0 {
			return
		}

		result += dist(actual, target) + (c-1)*len(waypoints)
		actual = target
	}

	step(0)
	for target := len(waypoints) - 1; target >= 1; target-- {
		step(target)
	}

	return strconv.Itoa(result)
}
