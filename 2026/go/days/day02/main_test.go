package day02_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day02"
)

func TestPart1(t *testing.T) {
	tests := map[string]string{
		"obbvb":  "16",
		"roygbv": "11",
		"vbgyor": "30",
		"vvvvvv": "35",
	}

	for in, want := range tests {
		t.Run(in, func(t *testing.T) {
			if got := day02.Part1([]string{in}); got != want {
				t.Errorf("Part1(%q) = %q, want %q", in, got, want)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	tests := map[string]string{
		"rybryb":             "32",
		"vrvbvg":             "33",
		"groovyyoyo":         "55",
		"roygbvroygbvroygbv": "103",
	}

	for in, want := range tests {
		t.Run(in, func(t *testing.T) {
			if got := day02.Part2([]string{in}); got != want {
				t.Errorf("Part2(%q) = %q, want %q", in, got, want)
			}
		})
	}
}
