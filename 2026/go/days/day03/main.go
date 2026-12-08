// Package day03 solves https://adventofcode.com/2026/day/3
package day03

import (
	"github.com/LaJase/advent-of-code/shared/go/grid"
	"strconv"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	size := len(input)
	result := 0

	for row := range size {
		for col := range size {
			if input[row][col] != '#' {
				continue
			}

			for s := 1; s < size-col; s++ {
				if row+s >= size {
					break
				}
				if input[row][col+s] == '#' && input[row+s][col] == '#' && input[row+s][col+s] == '#' {
					result++
				}
			}
		}
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	var trees []grid.Point
	isTree := make(map[grid.Point]bool)

	for row, line := range input {
		for col, ch := range line {
			if ch == '#' {
				pos := grid.Point{R: row, C: col}
				trees = append(trees, pos)
				isTree[pos] = true
			}
		}
	}

	result := 0
	treesSize := len(trees)

	for i := range treesSize {
		for i2 := range treesSize {
			if i2 == i {
				continue
			}

			a := trees[i]
			b := trees[i2]
			dr := b.R - a.R
			dc := b.C - a.C

			ptC := grid.Point{R: a.R - dc, C: a.C + dr}
			ptD := grid.Point{R: b.R - dc, C: b.C + dr}

			if isTree[ptC] && isTree[ptD] {
				result++
			}
		}
	}

	return strconv.Itoa(result / 4)
}
