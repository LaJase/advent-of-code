// Package day09 solves https://adventofcode.com/2026/day/9.
package day09

import (
	"fmt"
	"strconv"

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

// dir is one of the 4 directions. Its value is also its index in grid.Dirs4
// (up, right, down, left), so grid.Dirs4[d] is the offset to move toward d.
type dir int

const (
	north dir = iota
	east
	south
	west
)

// opposite returns the direction pointing back: north <-> south, east <-> west.
func (d dir) opposite() dir {
	return (d + 2) % 4
}

// connections lists, for each trace shape, the two directions it links to.
// It is the only table describing the shapes: every rule is derived from it.
var connections = map[byte][2]dir{
	'|': {north, south},
	'-': {east, west},
	'F': {south, east},
	'7': {south, west},
	'L': {north, east},
	'J': {north, west},
}

// connects reports whether tile links to its neighbor in direction d.
// Tiles that are not traces ('#', '.') link to nothing.
func connects(tile byte, d dir) bool {
	c, ok := connections[tile]
	return ok && (c[0] == d || c[1] == d)
}

// fits reports whether shape, placed at pos, agrees with every known neighbor:
// it must link toward d exactly when the neighbor in d links back toward it.
// The board edge and '#' never link back; a '.' neighbor gives no information.
func fits(board [][]byte, pos grid.Point, shape byte) bool {
	for d := north; d <= west; d++ {
		n := pos.Add(grid.Dirs4[d])
		inside := grid.InBounds(board, n)
		if inside && board[n.R][n.C] == '.' {
			continue
		}
		linksBack := inside && connects(board[n.R][n.C], d.opposite())
		if connects(shape, d) != linksBack {
			return false
		}
	}
	return true
}

// solve returns the shape of the damaged trace at pos and true when
// exactly one shape fits its neighbors. Otherwise it returns the tile
// unchanged and false.
func solve(board [][]byte, pos grid.Point) (byte, bool) {
	if board[pos.R][pos.C] != '.' {
		return board[pos.R][pos.C], false
	}

	var candidate byte
	count := 0
	for shape := range connections {
		if fits(board, pos, shape) {
			candidate = shape
			count++
		}
	}

	if count != 1 {
		return '.', false
	}
	return candidate, true
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	s := parse(input)

	for {
		found := false
		for r, row := range s.board {
			for c := range row {
				deduced, ok := solve(s.board, grid.Point{R: r, C: c})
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

	printBoard(s)

	return strconv.Itoa(computeTime(s.board))
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	result := 0
	return strconv.Itoa(result)
}
