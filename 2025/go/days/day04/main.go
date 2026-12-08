// Package day04 solves https://adventofcode.com/2025/day/4
package day04

import (
	"github.com/LaJase/advent-of-code/shared/go/grid"
	"strconv"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	g := grid.Parse(input)
	result := 0

	for row, line := range g {
		for col, ch := range line {
			if ch == '@' && countNeighbors(g, grid.Point{R: row, C: col}) < 4 {
				result++
			}
		}
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	g := grid.Parse(input)
	result := 0

	for {
		removed := 0
		for row, line := range g {
			for col, ch := range line {
				if ch == '@' && countNeighbors(g, grid.Point{R: row, C: col}) < 4 {
					g[row][col] = '.'
					removed++
				}
			}
		}

		result += removed
		if removed == 0 {
			break
		}
	}

	return strconv.Itoa(result)
}

// countNeighbors returns the number of rolls ('@') among the 8 neighbors of p in g.
func countNeighbors(g [][]byte, p grid.Point) int {
	count := 0
	for _, d := range grid.Dirs8 {
		n := p.Add(d)
		if grid.InBounds(g, n) && g[n.R][n.C] == '@' {
			count++
		}
	}
	return count
}
