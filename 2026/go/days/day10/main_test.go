package day10_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day10"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	t.Skip("fill example.txt and the expected value")

	input := input.MustLines("example.txt")
	want := "48384"
	if got := day10.Part1(input); got != want {
		t.Errorf("Part1() = %q, want %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("fill example.txt and the expected value")
}
