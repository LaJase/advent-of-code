package day02_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2025/go/days/day02"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "1227775554"
	if got := day02.Part1(input); got != want {
		t.Errorf("Part1() = %q, want %q", got, want)
	}
}

func TestPart2(t *testing.T) {
	input := input.MustLines("example.txt")
	want := "4174379265"
	if got := day02.Part2(input); got != want {
		t.Errorf("Part2() = %q, want %q", got, want)
	}
}
