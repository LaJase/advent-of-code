package day06_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day06"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "6"
	if got := day06.Part1(input); got != want {
		t.Errorf("Part1() = %q, want %q", got, want)
	}
}

// Part2 uses the targets of the real input: see TestLocate in
// internal_test.go for the example.
