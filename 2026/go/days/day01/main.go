// Package day01 solves https://adventofcode.com/2026/day/1
package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	occurences := make(map[int]int)

	for _, line := range input {
		lineInt := cast.ToInt(line)
		occurences[lineInt]++
	}

	keys := slices.Collect(maps.Keys(occurences))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(occurences[b], occurences[a])
	})

	top3 := keys[:min(3, len(keys))]

	result := 1
	for _, k := range top3 {
		result *= k
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	occurences := make(map[int]int)

	for _, line := range input {
		lineInt := cast.ToInt(line)
		occurences[lineInt]++
	}

	keys := slices.Collect(maps.Keys(occurences))

	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(occurences[a], occurences[b])
	})

	top3 := keys[:min(3, len(keys))]

	result := 1
	for _, k := range top3 {
		result *= k
	}

	return strconv.Itoa(result)
}
