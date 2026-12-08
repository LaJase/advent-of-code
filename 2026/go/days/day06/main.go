// Package day06 solves https://adventofcode.com/2026/day/6
package day06

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/cast"
	"github.com/LaJase/advent-of-code/shared/go/graph"
	"github.com/LaJase/advent-of-code/shared/go/grid"
)

// parse builds the graph of lights from the instruction manual.
func parse(input []string) graph.Graph {
	g := graph.New()

	for _, line := range input {
		node, edges, _ := strings.Cut(line, "-")
		a := cast.ToInt(node)

		for edge := range strings.SplitSeq(edges, ",") {
			g.AddEdge(a, cast.ToInt(edge))
		}
	}

	return g
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	g := parse(input)

	// Peel the outer layer (corners and borders) until only the center is left.
	for len(g) > 1 {
		var border []int
		for node, neighbors := range g {
			if len(neighbors) < 4 {
				border = append(border, node)
			}
		}

		for _, n := range border {
			g.RemoveNode(n)
		}
	}

	for center := range g {
		return strconv.Itoa(center)
	}

	return "0"
}

// Part2 solves the second part of the puzzle.
//
// The answer is the x,y position of light 2026. The runner only prints
// ints, so it is returned as x*1000 + y: 12022 means "12,22".
func Part2(input []string) string {
	// Positions given by the puzzle: R holds x, C holds y.
	targets := map[int]grid.Point{
		1: {R: 47, C: 30},
		2: {R: 29, C: 59},
		3: {R: 56, C: 35},
	}

	p := locate(parse(input), targets, 2026)
	return fmt.Sprint(p)
}

// locate returns the final position of light id once the grid is rotated,
// flipped and moved so that lights 1, 2 and 3 land on their targets.
func locate(g graph.Graph, targets map[int]grid.Point, id int) grid.Point {
	var corners []int
	for node, neighbors := range g {
		if len(neighbors) == 2 {
			corners = append(corners, node)
		}
	}

	a := corners[0]
	distA := g.DistancesFrom(a)

	side := math.MaxInt
	b := 0
	for _, c := range corners[1:] {
		if distA[c] < side {
			side = distA[c]
			b = c
		}
	}

	distB := g.DistancesFrom(b)

	local := map[int]grid.Point{}
	for _, n := range []int{1, 2, 3, id} {
		local[n] = findPos(distA[n], distB[n], side)
	}

	bools := []bool{false, true}
	for _, swap := range bools {
		for _, negR := range bools {
			for _, negC := range bools {
				pt1 := changeOrientation(local[1], swap, negR, negC)
				offset := targets[1].Sub(pt1)

				pt2 := changeOrientation(local[2], swap, negR, negC)
				pt3 := changeOrientation(local[3], swap, negR, negC)

				if pt2.Add(offset) == targets[2] && pt3.Add(offset) == targets[3] {
					return changeOrientation(local[id], swap, negR, negC).Add(offset)
				}
			}
		}
	}

	return grid.Point{}
}

// changeOrientation applies change grid orientations to p:
func changeOrientation(p grid.Point, swap, negR, negC bool) grid.Point {
	if swap {
		p.R, p.C = p.C, p.R
	}
	if negR {
		p.R = -p.R
	}
	if negC {
		p.C = -p.C
	}
	return p
}

// findPos returns the (row, col) of a node from its distances to corner A
func findPos(dA, dB, side int) grid.Point {
	r := (dA + dB - side) / 2
	c := (side + dA - dB) / 2

	return grid.Point{R: r, C: c}
}
