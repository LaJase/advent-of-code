// Package day10 solves https://adventofcode.com/2026/day/10
package day10

import (
	"strconv"

	"github.com/LaJase/advent-of-code/shared/go/grid"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	result := 1

	starts := []grid.Point{}
	ends := make(map[grid.Point]bool)
	tiles := make(map[grid.Point]bool)

	areasRes := make(map[int]int)

	for r, line := range input {
		for c, item := range line {
			if item == '@' {
				starts = append(starts, grid.Point{R: r, C: c})
			}
			if item == 'S' {
				ends[grid.Point{R: r, C: c}] = true
			}
			if item == '.' {
				tiles[grid.Point{R: r, C: c}] = true
			}
		}
	}

	for _, s := range starts {
		areasRes[s.R] += solveArea(s, tiles, ends)
	}

	for _, s := range areasRes {
		result = s * result
	}

	return strconv.Itoa(result)
}

func solveArea(start grid.Point, tiles, ends map[grid.Point]bool) int {
	type node struct {
		p     grid.Point
		depth int
	}
	q := []node{{p: start, depth: 0}}
	visited := map[grid.Point]bool{}

	for len(q) > 0 {
		cur := q[0]
		q = q[1:]

		if ends[cur.p] {
			return cur.depth
		}

		for _, dir := range grid.Dirs4 {
			np := cur.p.Add(dir)
			if visited[np] {
				continue
			}
			if tiles[np] || ends[np] {
				visited[np] = true
				q = append(q, node{p: np, depth: cur.depth + 1})
			}
		}
	}
	return 0
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	result := 1

	starts := make(map[int][]grid.Point)
	ends := make(map[grid.Point]bool)
	tiles := make(map[grid.Point]bool)

	areasRes := make(map[int]int)

	for r, line := range input {
		for c, item := range line {
			if item == '@' {
				starts[r] = append(starts[r], grid.Point{R: r, C: c})
			}
			if item == 'S' {
				ends[grid.Point{R: r, C: c}] = true
			}
			if item == '.' {
				tiles[grid.Point{R: r, C: c}] = true
			}
		}
	}

	for k, v := range starts {
		areasRes[k] += solveAreaMulti(v, tiles, ends)
	}

	for _, s := range areasRes {
		result = s * result
	}

	return strconv.Itoa(result)
}

func solveAreaMulti(starts []grid.Point, tiles, ends map[grid.Point]bool) int {
	type node struct {
		ps    []grid.Point
		depth int
	}

	encode := func(ps []grid.Point) string {
		// ordre conservé: agent i reste agent i
		b := make([]byte, 0, len(ps)*12)
		for _, p := range ps {
			b = append(b, strconv.Itoa(p.R)...)
			b = append(b, ',')
			b = append(b, strconv.Itoa(p.C)...)
			b = append(b, ';')
		}
		return string(b)
	}

	isGoal := func(ps []grid.Point) bool {
		for _, p := range ps {
			if !ends[p] {
				return false
			}
		}
		return true
	}

	startState := append([]grid.Point(nil), starts...)
	q := []node{{ps: startState, depth: 0}}
	visited := map[string]bool{encode(startState): true}

	for len(q) > 0 {
		cur := q[0]
		q = q[1:]

		if isGoal(cur.ps) {
			return cur.depth
		}

		for _, dir := range grid.Dirs4 {
			next := make([]grid.Point, len(cur.ps))
			for i, p := range cur.ps {
				np := p.Add(dir)
				if tiles[np] || ends[np] {
					next[i] = np
				} else {
					next[i] = p
				}
			}

			k := encode(next)
			if visited[k] {
				continue
			}
			visited[k] = true
			q = append(q, node{ps: next, depth: cur.depth + 1})
		}
	}

	return 0 
}
