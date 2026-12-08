package day08_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day08"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	t.Skip("fill example.txt and the expected value")

	input := input.MustLines("example.txt")
	want := 0
	if got := day08.Part1(input); got != want {
		t.Errorf("Part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("fill example.txt and the expected value")

	input := input.MustLines("example.txt")
	want := 0
	if got := day08.Part2(input); got != want {
		t.Errorf("Part2() = %d, want %d", got, want)
	}
}
