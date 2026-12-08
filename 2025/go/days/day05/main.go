// Package day05 solves https://adventofcode.com/2025/day/5
package day05

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

type plage struct {
	start, end int
}

func extractPlage(line string) plage {
	r := strings.Split(line, "-")
	res := plage{cast.ToInt(r[0]), cast.ToInt(r[1])}
	return res
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	isIng := false
	allPlage := []plage{}
	result := 0

	for _, line := range input {
		if len(line) == 0 {
			isIng = true
			continue
		}

		if !isIng {
			allPlage = append(allPlage, extractPlage(line))
			continue
		}

		for _, p := range allPlage {
			ing := cast.ToInt(line)
			if ing >= p.start && ing <= p.end {
				result++
				break
			}
		}
	}

	return strconv.Itoa(result)
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	result := 0
	allPlage := []plage{}

	for _, line := range input {
		if len(line) == 0 {
			break
		}

		allPlage = append(allPlage, extractPlage(line))
	}

	slices.SortFunc(allPlage, func(a, b plage) int {
		return cmp.Compare(a.start, b.start)
	})

	plagesCourantes := allPlage[0]

	for _, pos := range allPlage {
		if pos.start <= plagesCourantes.end {
			plagesCourantes.end = max(pos.end, plagesCourantes.end)
			continue
		} else {
			result += plagesCourantes.end - plagesCourantes.start + 1
			plagesCourantes = pos
		}
	}

	result += plagesCourantes.end - plagesCourantes.start + 1

	return strconv.Itoa(result)
}
