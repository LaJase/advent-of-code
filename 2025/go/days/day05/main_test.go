package day05_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2025/go/days/day05"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{"example.txt", input.MustLines("example.txt"), "3"},

		// Not from the statement: edge cases.
		{"id on range start", []string{"3-5", "", "3"}, "1"},
		{"id on range end", []string{"3-5", "", "5"}, "1"},
		{"id just outside", []string{"3-5", "", "2", "6"}, "0"},
		{"single-value range", []string{"7-7", "", "6", "7", "8"}, "1"},
		{"overlapping ranges count once", []string{"1-10", "5-15", "", "7"}, "1"},
		{"duplicate ids count twice", []string{"1-3", "", "2", "2"}, "2"},
		{"no ids", []string{"1-3", ""}, "0"},
		{"large values", []string{"71094422634404-73162149278763", "", "72000000000000", "73162149278764"}, "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day05.Part1(tt.input); got != tt.want {
				t.Errorf("Part1() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		input []string
		want  string
	}{
		{"example.txt", input.MustLines("example.txt"), "14"},

		// Not from the statement: edge cases.
		{"single range", []string{"3-5", "", "4"}, "3"},
		{"disjoint ranges", []string{"1-2", "5-6", ""}, "4"},
		{"contained range", []string{"1-10", "2-3", ""}, "10"},
		{"contained then inside the first", []string{"1-10", "2-3", "5-8", ""}, "10"},
		{"shared bound", []string{"10-14", "14-16", ""}, "7"},
		{"adjacent ranges", []string{"3-5", "6-8", ""}, "6"},
		{"duplicate ranges", []string{"3-5", "3-5", ""}, "3"},
		{"same start", []string{"1-3", "1-8", ""}, "8"},
		{"unsorted input", []string{"16-20", "3-5", "10-14", ""}, "13"},
		{"large values", []string{"71094422634404-73162149278763", ""}, "2067726644360"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day05.Part2(tt.input); got != tt.want {
				t.Errorf("Part2() = %q, want %q", got, tt.want)
			}
		})
	}
}

func BenchmarkPart1(b *testing.B) {
	lines, err := input.Lines("../../../puzzles/day05.txt")
	if err != nil {
		b.Skip("real input missing:", err)
	}

	for b.Loop() {
		day05.Part1(lines)
	}
}
