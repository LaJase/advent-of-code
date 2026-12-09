// Package day09 solves https://adventofcode.com/2026/day/9.
package day09

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/grid"
)

var traceValues = map[byte]int{
	'#': 0,
	'.': 0,
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

type state struct {
	board [][]byte
	nbC   int
	nbR   int
}

func parse(input []string) state {
	if len(input) == 0 {
		return state{}
	}
	return state{board: grid.Parse(input), nbR: len(input), nbC: len(input[0])}
}

func computeTime(board [][]byte) int {
	result := 0
	for r, row := range board {
		for c, cell := range row {
			result += (1 + r + 1000*c) * traceValues[cell]
		}
	}
	return result
}

func printBoard(s state) {
	for r := range s.nbR {
		line := ""
		for c := range s.nbC {
			line = line + string(s.board[r][c])
		}
		fmt.Println(line)
	}
	fmt.Println()
}

var look = map[string]grid.Point{
	"W": {R: 0, C: -1},
	"E": {R: 0, C: 1},
	"N": {R: -1, C: 0},
	"S": {R: 1, C: 0},
}

var invalidIfMissing = map[string]string{
	"E": "F-L",
	"W": "J-7",
	"S": "F|7",
	"N": "J|L",
}

var invalidIfPresent = map[string]map[byte]string{
	"E": {
		'|': "F-L",
		'F': "F-L",
		'L': "F-L",
		'#': "F-L",
		'7': "J|7",
		'J': "J|7",
		'-': "J|7",
	},
	"W": {
		'|': "J-7",
		'7': "J-7",
		'J': "J-7",
		'#': "J-7",
		'-': "F|L",
		'F': "F|L",
		'L': "F|L",
	},
	"S": {
		'-': "F|7",
		'F': "F|7",
		'7': "F|7",
		'#': "F|7",
		'|': "L-J",
		'J': "L-J",
		'L': "L-J",
	},
	"N": {
		'-': "J|L",
		'L': "J|L",
		'J': "J|L",
		'#': "J|L",
		'|': "F-7",
		'7': "F-7",
		'F': "F-7",
	},
}

func removeAnyChars(s, removeChars string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(removeChars, r) {
			return -1
		}
		return r
	}, s)
}

func findShape(board [][]byte, pos grid.Point) (byte, bool) {
	if board[pos.R][pos.C] != '.' {
		return board[pos.R][pos.C], false
	}

	possibilities := "-|J7LF"
	for k, v := range look {
		n := pos.Add(v)
		if !grid.InBounds(board, n) {
			possibilities = removeAnyChars(possibilities, invalidIfMissing[k])
		} else {
			if toRemove, ok := invalidIfPresent[k][board[n.R][n.C]]; ok {
				possibilities = removeAnyChars(possibilities, toRemove)
			}
		}
	}

	if len(possibilities) == 0 {
		return '.', false
	}

	if len(possibilities) > 1 {
		return '.', false
	}

	return possibilities[0], true
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	s := parse(input)

	for {
		found := false
		for r, row := range s.board {
			for c := range row {
				deduced, ok := findShape(s.board, grid.Point{R: r, C: c})
				if ok {
					found = true
				}
				row[c] = deduced
			}
		}
		if !found {
			break
		}
	}

	return strconv.Itoa(computeTime(s.board))
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	result := 0
	return strconv.Itoa(result)
}
