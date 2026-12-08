// Package day03 solves https://adventofcode.com/2025/day/3
package day03

import (
	"strconv"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

var nbs = []int{9, 8, 7, 6, 5, 4, 3, 2, 1}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	result := 0

	for _, line := range input {
		indFound := 0

		for _, nb := range nbs {
			ind := strings.Index(line[:len(line)-1], cast.ToString(nb))
			if ind < 0 {
				continue
			}

			result += nb * 10
			indFound = ind
			break
		}

		for _, nb := range nbs {
			ind := strings.Index(line[indFound+1:], cast.ToString(nb))
			if ind < 0 {
				continue
			}

			result += nb
			break
		}
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	result := 0

	for _, line := range input {
		startInd := 0
		lineRes := 0
		for size := 12; size > 0; size-- {
			for _, nb := range nbs {
				ind := strings.Index(line[startInd:len(line)-size+1], cast.ToString(nb))
				if ind < 0 {
					continue
				}

				startInd += ind + 1
				lineRes = lineRes*10 + nb
				break
			}
		}
		result += lineRes
	}

	return strconv.Itoa(result)
}
