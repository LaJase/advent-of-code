package day04_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2025/go/days/day04"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want string
	}{
		{"single roll", []string{"@"}, "1"},
		{"no roll", []string{"..."}, "0"},
		{"row of rolls", []string{"@@@@@"}, "5"},
		{"square 2x2", []string{"@@", "@@"}, "4"},
		{"full 3x3", []string{"@@@", "@@@", "@@@"}, "4"},
		{"exactly four neighbors", []string{".@.", "@@@", ".@."}, "4"},
		{"diagonals only", []string{"@.@", ".@.", "@.@"}, "4"},
		{"example.txt", input.MustLines("example.txt"), "13"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day04.Part1(tt.grid); got != tt.want {
				t.Errorf("Part1() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want string
	}{
		{"single roll", []string{"@"}, "1"},
		{"no roll", []string{"..."}, "0"},
		{"cascade 3x3", []string{"@@@", "@@@", "@@@"}, "9"},
		{"cross", []string{".@.", "@@@", ".@."}, "5"},
		{"diagonals only", []string{"@.@", ".@.", "@.@"}, "5"},
		{"stuck after corners", []string{"@@@@@", "@@@@@", "@@@@@", "@@@@@", "@@@@@"}, "4"},
		{"example.txt", input.MustLines("example.txt"), "43"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day04.Part2(tt.grid); got != tt.want {
				t.Errorf("Part2() = %q, want %q", got, tt.want)
			}
		})
	}
}
