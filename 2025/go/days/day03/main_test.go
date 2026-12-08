package day03_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2025/go/days/day03"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name  string
		banks []string
		want  string
	}{
		{"first two", []string{"987654321111111"}, "98"},
		{"first and last", []string{"811111111111119"}, "89"},
		{"last two", []string{"234234234234278"}, "78"},
		{"middle", []string{"818181911112111"}, "92"},
		{"example.txt", input.MustLines("example.txt"), "357"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day03.Part1(tt.banks); got != tt.want {
				t.Errorf("Part1() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := []struct {
		name  string
		banks []string
		want  string
	}{
		{"drop trailing ones", []string{"987654321111111"}, "987654321111"},
		{"keep last nine", []string{"811111111111119"}, "811111111119"},
		{"drop near start", []string{"234234234234278"}, "434234234278"},
		{"drop front ones", []string{"818181911112111"}, "888911112111"},
		{"example.txt", input.MustLines("example.txt"), "3121910778619"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day03.Part2(tt.banks); got != tt.want {
				t.Errorf("Part2() = %q, want %q", got, tt.want)
			}
		})
	}
}
