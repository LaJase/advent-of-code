package day05_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day05"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

const realInput = "../../../puzzles/day05.txt"

func BenchmarkPart1(b *testing.B) {
	lines := input.MustLines(realInput)
	for b.Loop() {
		day05.Part1(lines)
	}
}

func BenchmarkPart2(b *testing.B) {
	lines := input.MustLines(realInput)
	for b.Loop() {
		day05.Part2(lines)
	}
}
