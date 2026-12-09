package day09_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day09"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want string
	}{
		{"counting", []string{"F-7", "|#|", "L-J"}, "50104"},
		{"replaceAndCount", []string{"...#..", "......", "F...F.", "L..7..", "......", "...#.."}, "290521"},
		{"biggerExample", input.MustLines("example.txt"), "1853455"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day09.Part1(tt.grid); got != tt.want {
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
		{"counting", []string{"F-7", "|#|", "L-J"}, "50104"},
		{"replaceAndCount", []string{"...#..", "......", "F...F.", "L..7..", "......", "...#.."}, "662985"},
		{"biggerExample", input.MustLines("example.txt"), "2663193"},
		// The repaired boards from the statement: nothing left to deduce.
		{"alreadyRepaired", []string{"F-7#F7", "L7|FJ|", "FJLJFJ", "L7F7L7", "FJ|L7|", "L-J#LJ"}, "662985"},
		{"biggerAlreadyRepaired", []string{
			"F7F-7F7F-7",
			"|||FJ||L7|",
			"||||FJL-J|",
			"|LJLJF---J",
			"L--7#L---7",
			"F--JF-7F7|",
			"|F7#L7||||",
			"|||F7|LJLJ",
			"|||||L---7",
			"LJLJL----J",
		}, "2663193"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day09.Part2(tt.grid); got != tt.want {
				t.Errorf("Part2() = %q, want %q", got, tt.want)
			}
		})
	}
}
