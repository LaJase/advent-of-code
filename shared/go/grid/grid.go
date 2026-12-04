// Package grid holds helpers for 2D character grids, a recurring shape
// in Advent of Code inputs.
package grid

// Point is a position in a grid (row R, column C), or an offset between
// two positions.
type Point struct {
	R, C int
}

// Add returns p moved by d.
func (p Point) Add(d Point) Point {
	return Point{p.R + d.R, p.C + d.C}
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
