package day05_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day05"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "4268"
	if got := day05.Part1(input); got != want {
		t.Errorf("Part1() = %q, want %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "35332647"
	if got := day05.Part2(input); got != want {
		t.Errorf("Part2() = %q, want %q", got, want)
	}
}
