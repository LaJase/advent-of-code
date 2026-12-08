package day08_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day08"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "dceacbed"
	if got := day08.Part1(input); got != want {
		t.Errorf("Part1() = %q, want %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "edebcaac"
	if got := day08.Part2(input); got != want {
		t.Errorf("Part2() = %q, want %q", got, want)
	}
}
