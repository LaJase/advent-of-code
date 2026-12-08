package day04_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day04"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name     string
		barcodes []string
		want     string
	}{
		{"fully known", []string{"rgbrgbrgbr"}, "3"},
		{"one unknown", []string{"?rv"}, "2"},
		{"sparse", []string{"o??v???y"}, "5"},
		{"two choices", []string{"??bg?v??"}, "4"},
		{"single color", []string{"??b?????"}, "1"},
		{"all unknown", []string{"???"}, "1"},
		{"example.txt", input.MustLines("example.txt"), "16"},

		// Not from the statement: colors that repeat.
		{"same color twice", []string{"rr"}, "1"},
		{"repeated color conflicts", []string{"rgg"}, "3"},
		{"conflict after a joker", []string{"r?r?g"}, "3"},
		{"late conflict", []string{"gbgbb"}, "5"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day04.Part1(tt.barcodes); got != tt.want {
				t.Errorf("Part1() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name     string
		document []string
		want     string
	}{
		{"single line", []string{"rgbrgbrgbr"}, "3"},
		{"split pattern", []string{"rgb", "rgb", "rgbr"}, "3"},
		{"conflict across lines", []string{"rg", "gr"}, "3"},
		{"example2.txt", input.MustLines("example2.txt"), "16"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day04.Part2(tt.document); got != tt.want {
				t.Errorf("Part2() = %q, want %q", got, tt.want)
			}
		})
	}
}

func BenchmarkPart2(b *testing.B) {
	lines, err := input.Lines("../../../puzzles/day04.txt")
	if err != nil {
		b.Skip("real input missing:", err)
	}

	for b.Loop() {
		day04.Part2(lines)
	}
}
