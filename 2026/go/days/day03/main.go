// Package day03 solves https://adventofcode.com/2026/day/3
package day03

// Part1 solves the first part of the puzzle.
func Part1(input []string) int {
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

	return result
}

type point struct {
	r, c int
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) int {
	var trees []point
	isTree := make(map[point]bool)

	for row, line := range input {
		for col, ch := range line {
			if ch == '#' {
				pos := point{row, col}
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
			dr := b.r - a.r
			dc := b.c - a.c

			ptC := point{a.r - dc, a.c + dr}
			ptD := point{b.r - dc, b.c + dr}

			if isTree[ptC] && isTree[ptD] {
				result++
			}
		}
	}

	return result / 4
}
