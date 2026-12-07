package day07_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day07"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	input := input.MustLines("example.txt")
	want := 1018513797
	if got := day07.Part1(input); got != want {
		t.Errorf("Part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	t.Skip("No examples in the AoC text")
	input := input.MustLines("example.txt")
	want := 0
	if got := day07.Part2(input); got != want {
		t.Errorf("Part2() = %d, want %d", got, want)
	}
}
