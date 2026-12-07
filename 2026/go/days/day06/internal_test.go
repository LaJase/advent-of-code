package day06

import (
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/grid"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestLocate(t *testing.T) {
	g := parse(input.MustLines("example.txt"))
	targets := map[int]grid.Point{
		1: {R: 11, C: 20},
		2: {R: 10, C: 22},
		3: {R: 12, C: 20},
	}

	// The corners are picked in map order: run several times so that
	// every choice of A and B gets a chance to be tested.
	for range 20 {
		if got, want := locate(g, targets, 7), (grid.Point{R: 12, C: 22}); got != want {
			t.Fatalf("locate(7) = %v, want %v", got, want)
		}
	}
}

func TestChangeOrientationGives8DistinctPoints(t *testing.T) {
	seen := map[grid.Point]bool{}
	bools := []bool{false, true}
	for _, swap := range bools {
		for _, negR := range bools {
			for _, negC := range bools {
				seen[changeOrientation(grid.Point{R: 1, C: 2}, swap, negR, negC)] = true
			}
		}
	}

	if len(seen) != 8 {
		t.Fatalf("got %d distinct orientations, want 8: %v", len(seen), seen)
	}
}
