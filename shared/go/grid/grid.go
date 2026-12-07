// Package grid holds helpers for 2D character grids, a recurring shape
// in Advent of Code inputs.
package grid

import (
	"fmt"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

// Point is a position in a grid (row R, column C), or an offset between
// two positions.
type Point struct {
	R, C int
}

// Add returns p moved by d.
func (p Point) Add(d Point) Point {
	return Point{p.R + d.R, p.C + d.C}
}

// Sub returns the offset that moves q to p (p - q).
func (p Point) Sub(q Point) Point {
	return Point{p.R - q.R, p.C - q.C}
}

// String returns p formatted as "(R, C)".
func (p Point) String() string {
	return fmt.Sprintf("(%d, %d)", p.R, p.C)
}

// ParsePoint parses "a,b" into Point{R: a, C: b}. Signs are allowed
// ("+17,-161"). It panics if s is not two comma-separated integers.
func ParsePoint(s string) Point {
	x, y, _ := strings.Cut(s, ",")
	return Point{R: cast.ToInt(x), C: cast.ToInt(y)}
}

// Dirs4 are the offsets to the 4 orthogonal neighbors: up, right, down, left.
var Dirs4 = []Point{
	{-1, 0},
	{0, 1},
	{1, 0},
	{0, -1},
}

// Dirs8 are the offsets to the 8 neighbors, diagonals included,
// row by row from the top-left one.
var Dirs8 = []Point{
	{-1, -1},
	{-1, 0},
	{-1, 1},
	{0, -1},
	{0, 1},
	{1, -1},
	{1, 0},
	{1, 1},
}

// Parse returns a modifiable copy of the lines, one []byte per row.
func Parse(lines []string) [][]byte {
	g := make([][]byte, len(lines))
	for i, line := range lines {
		g[i] = []byte(line)
	}
	return g
}

// InBounds reports whether p is a cell of g. Rows may have different lengths.
func InBounds(g [][]byte, p Point) bool {
	return p.R >= 0 && p.R < len(g) && p.C >= 0 && p.C < len(g[p.R])
}
