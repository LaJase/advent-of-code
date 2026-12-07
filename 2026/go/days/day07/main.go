// Package day07 solves https://adventofcode.com/2026/day/7
package day07

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/grid"
)

type instruction int

const (
	at instruction = iota
	from
	between
)

type rule struct {
	kind    instruction
	name    string
	depends []string
	point   grid.Point
}

// String returns the name of the instruction kind.
func (i instruction) String() string {
	switch i {
	case at:
		return "at"
	case from:
		return "from"
	case between:
		return "between"
	default:
		return fmt.Sprintf("instruction(%d)", int(i))
	}
}

func (r rule) String() string {
	depends := fmt.Sprint(r.depends)
	return fmt.Sprintf("name: %-6s kind: %7s depends: %-15s point: %v",
		r.name, r.kind, depends, r.point)
}

func midpoint(a, b grid.Point) grid.Point {
	return grid.Point{
		R: (a.R + b.R) / 2,
		C: (a.C + b.C) / 2,
	}
}

func parseInput(input []string) map[string][]rule {
	rules := map[string][]rule{}

	for _, line := range input {
		a := strings.Fields(line)
		name := a[0]

		var r rule
		switch {
		case a[2] == "at":
			r = rule{kind: at, name: name, point: grid.ParsePoint(a[3])}
		case a[2] == "between":
			r = rule{kind: between, name: name, depends: []string{a[3], a[5]}}
		case a[3] == "from":
			r = rule{kind: from, name: name, depends: []string{a[4]}, point: grid.ParsePoint(a[2])}
		}

		rules[name] = append(rules[name], r)
	}
	return rules
}

// Part1 solves the first part of the puzzle.
func Part1(input []string) int {
	rules := parseInput(input)
	// printRules(rules)
	result := computePosition("SHOVEL", rules)
	fmt.Println(result)

	return result.R*100000 + result.C
}

func computePosition(name string, rules map[string][]rule) grid.Point {
	r := rules[name][0]

	switch r.kind {
	case at:
		return r.point
	case from:
		return r.point.Add(computePosition(r.depends[0], rules))
	case between:
		pt1 := computePosition(r.depends[0], rules)
		pt2 := computePosition(r.depends[1], rules)
		return midpoint(pt1, pt2)
	}

	panic("Not normal")
}

func printRules(rules map[string][]rule) {
	for _, name := range slices.Sorted(maps.Keys(rules)) {
		for _, r := range rules[name] {
			fmt.Println(r)
		}
	}
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) int {
	rules := parseInput(input)

	// X cannot be found by following the rules one by one: every line is
	// turned into an equation and they are all solved together (see
	// equations.go). The x and y axes are independent.
	x := solveFor("X", rules, func(p grid.Point) int { return p.R })
	y := solveFor("X", rules, func(p grid.Point) int { return p.C })

	return x*100000 + y
}
