package day01_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day01"
	"github.com/LaJase/advent-of-code/2026/go/pkg"
)

func TestPart1(t *testing.T) {
	input := pkg.MustLoadInputLines("example.txt")
	want := 186276
	if got := day01.Part1(input); got != want {
		t.Errorf("Part1() = %d, want %d", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := pkg.MustLoadInputLines("example.txt")
	want := 193050
	if got := day01.Part2(input); got != want {
		t.Errorf("Part2() = %d, want %d", got, want)
	}
}
