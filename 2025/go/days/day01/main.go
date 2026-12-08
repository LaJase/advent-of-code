// Package day01 solves https://adventofcode.com/2025/day/1
package day01

import (
	"github.com/LaJase/advent-of-code/shared/go/cast"
	"github.com/LaJase/advent-of-code/shared/go/mathx"
	"strconv"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	pos := 50
	cpt := 0

	for _, line := range input {
		dist := cast.ToInt(line[1:])

		if line[0:1] == "L" {
			pos = mathx.Mod(pos-dist, 100)
		} else {
			pos = mathx.Mod(pos+dist, 100)
		}

		if pos == 0 {
			cpt++
		}
	}

	return strconv.Itoa(cpt)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	pos := 50
	cpt := 0

	for _, line := range input {
		dir := line[0]
		dist := cast.ToInt(line[1:])

		for dist > 0 {
			var step int
			if dir == 'R' {
				if pos == 0 {
					step = 100
				} else {
					step = 100 - pos
				}

				if dist >= step {
					dist -= step
					pos = 0
					cpt++
				} else {
					pos += dist
					dist = 0
				}
			} else {
				if pos == 0 {
					step = 100
				} else {
					step = pos
				}

				if dist >= step {
					dist -= step
					pos = 0
					cpt++
				} else {
					pos = mathx.Mod(pos-dist, 100)
					dist = 0
				}
			}
		}
	}

	return strconv.Itoa(cpt)
}
