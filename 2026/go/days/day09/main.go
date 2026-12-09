// Package day09 solves https://adventofcode.com/2026/day/9.
package day09

import (
	"fmt"
	"strconv"

	"github.com/LaJase/advent-of-code/shared/go/grid"
	"github.com/LaJase/advent-of-code/shared/go/queue"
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

// findShape returns the shape of the damaged trace at pos and true when
// exactly one shape fits its neighbors. Otherwise it returns the tile
// unchanged and false.
func findShape(board [][]byte, pos grid.Point) (byte, bool) {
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

func fillFifo(s state) queue.Queue[grid.Point] {
	var q queue.Queue[grid.Point]

	for r, row := range s.board {
		for c := range row {
			if row[c] == '.' {
				q.Push(grid.Point{R: r, C: c})
			}
		}
	}

	return q
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	s := parse(input)
	q := fillFifo(s)

	for !q.IsEmpty() {
		point, _ := q.Pop()

		deduced, ok := findShape(s.board, point)
		if !ok {
			continue
		}
		s.board[point.R][point.C] = deduced

		for _, offset := range grid.Dirs4 {
			n := point.Add(offset)
			if grid.InBounds(s.board, n) && s.board[n.R][n.C] == '.' {
				q.Push(n)
			}
		}
	}

	return strconv.Itoa(computeTime(s.board))
}

func findPossibilities(board [][]byte, pos grid.Point) []byte {
	if tile := board[pos.R][pos.C]; tile != '.' {
		return []byte{tile}
	}

	var candidates []byte
	for shape := range connections {
		if fits(board, pos, shape) {
			candidates = append(candidates, shape)
		}
	}
	return candidates
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	s := parse(input)

	solved, ok := solve(s.board, fillFifo(s))
	if !ok {
		return "no solution"
	}
	return strconv.Itoa(computeTime(solved))
}

// pushDamagedNeighbors queues the damaged traces next to pos.
func pushDamagedNeighbors(board [][]byte, pos grid.Point, q *queue.Queue[grid.Point]) {
	for _, offset := range grid.Dirs4 {
		n := pos.Add(offset)
		if grid.InBounds(board, n) && board[n.R][n.C] == '.' {
			q.Push(n)
		}
	}
}

// propagate fills, in place, every damaged trace reachable from q that can
// take only one shape, until nothing more can be deduced. It never guesses:
// a trace with several possible shapes is left damaged. It returns false when
// a damaged trace has no possible shape left: the board cannot be repaired.
func propagate(board [][]byte, q queue.Queue[grid.Point]) bool {
	for !q.IsEmpty() {
		point, _ := q.Pop()
		if board[point.R][point.C] != '.' {
			continue // already deduced since it was queued
		}

		candidates := findPossibilities(board, point)
		switch len(candidates) {
		case 0:
			return false
		case 1:
			board[point.R][point.C] = candidates[0]
			pushDamagedNeighbors(board, point, &q)
		}
	}
	return true
}

// solve repairs every damaged trace so that the board forms a single closed
// loop. q holds the damaged traces to look at first. board is modified in
// place; on success the repaired board is returned with true.
func solve(board [][]byte, q queue.Queue[grid.Point]) ([][]byte, bool) {
	if !propagate(board, q) || hasClosedSubLoop(board) {
		return nil, false
	}

	// Pick the damaged trace with the fewest possible shapes: fewest branches.
	var (
		best      grid.Point
		bestShape []byte
		found     bool
	)
	for r, row := range board {
		for c, tile := range row {
			if tile != '.' {
				continue
			}
			pos := grid.Point{R: r, C: c}
			candidates := findPossibilities(board, pos)
			if len(candidates) == 0 {
				return nil, false
			}
			if !found || len(candidates) < len(bestShape) {
				best, bestShape, found = pos, candidates, true
			}
		}
	}

	if !found { // nothing damaged left
		return board, isSingleLoop(board)
	}

	for _, shape := range bestShape {
		guess := cloneBoard(board)
		guess[best.R][best.C] = shape

		var next queue.Queue[grid.Point]
		pushDamagedNeighbors(guess, best, &next)

		if solved, ok := solve(guess, next); ok {
			return solved, true
		}
	}
	return nil, false
}

// cloneBoard returns a deep copy of board: every row is copied, so changing
// the copy never changes the original.
func cloneBoard(board [][]byte) [][]byte {
	clone := make([][]byte, len(board))
	for r, row := range board {
		clone[r] = append([]byte(nil), row...)
	}
	return clone
}

// isSingleLoop reports whether all the traces of a fully repaired board form
// one closed loop: walking the loop from any trace must visit every trace.
func isSingleLoop(board [][]byte) bool {
	traces := 0
	var start grid.Point
	for r, row := range board {
		for c, tile := range row {
			if _, ok := connections[tile]; ok {
				if traces == 0 {
					start = grid.Point{R: r, C: c}
				}
				traces++
			}
		}
	}
	if traces == 0 {
		return false
	}

	// Leave start through its first connection, then always take the exit
	// that is not the way we came in.
	prev, pos := start, start.Add(grid.Dirs4[connections[board[start.R][start.C]][0]])
	length := 1
	for pos != start {
		if !grid.InBounds(board, pos) {
			return false
		}
		shape, ok := connections[board[pos.R][pos.C]]
		if !ok {
			return false
		}
		next := pos.Add(grid.Dirs4[shape[0]])
		if next == prev {
			next = pos.Add(grid.Dirs4[shape[1]])
		}
		prev, pos = pos, next
		length++
		if length > traces {
			return false
		}
	}
	return length == traces
}

// hasClosedSubLoop reports whether some traces already form a closed loop that
// leaves out other tiles: such a loop can never become the single circuit.
func hasClosedSubLoop(board [][]byte) bool {
	tiles := 0 // every tile but obstructions must end up in the loop
	for _, row := range board {
		for _, tile := range row {
			if tile != '#' {
				tiles++
			}
		}
	}

	visited := make([][]bool, len(board))
	for r := range board {
		visited[r] = make([]bool, len(board[r]))
	}

	for r, row := range board {
		for c, tile := range row {
			if visited[r][c] {
				continue
			}
			if _, ok := connections[tile]; !ok {
				continue
			}
			if n, closed := walkChain(board, grid.Point{R: r, C: c}, visited); closed && n < tiles {
				return true
			}
		}
	}
	return false
}

// walkChain follows the traces linked to start, marking them visited. It
// returns how many traces it walked through and whether it came back to start,
// i.e. whether they form a closed loop. It stops at the first tile that does
// not link back: a damaged trace, an obstruction or the board edge.
func walkChain(board [][]byte, start grid.Point, visited [][]bool) (int, bool) {
	visited[start.R][start.C] = true
	d := connections[board[start.R][start.C]][0]
	pos, length := start, 1
	for {
		next := pos.Add(grid.Dirs4[d])
		if next == start {
			return length, true
		}
		if !grid.InBounds(board, next) || visited[next.R][next.C] ||
			!connects(board[next.R][next.C], d.opposite()) {
			return length, false
		}
		visited[next.R][next.C] = true
		length++

		// Leave next through its other connection.
		shape := connections[board[next.R][next.C]]
		if shape[0] == d.opposite() {
			d = shape[1]
		} else {
			d = shape[0]
		}
		pos = next
	}
}
