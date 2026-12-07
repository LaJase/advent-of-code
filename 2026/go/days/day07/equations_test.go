package day07

import (
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/grid"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func row(p grid.Point) int { return p.R }
func col(p grid.Point) int { return p.C }

// The mini example solved by hand: following the rules one by one gets
// stuck, but solving the equations together gives A = 14, B = 18, X = 18.
func TestSolveForMiniExample(t *testing.T) {
	rules := parseInput([]string{
		"K is at 10,0",
		"A is between X and K",
		"B is +4,+0 from A",
		"A is between B and K",
	})

	for name, want := range map[string]int{"A": 14, "B": 18, "X": 18, "K": 10} {
		if got := solveFor(name, rules, row); got != want {
			t.Errorf("solveFor(%s) = %d, want %d", name, got, want)
		}
	}
}

// On the example of part 1, the equations must find the same SHOVEL as
// computePosition.
func TestSolveForMatchesPart1(t *testing.T) {
	rules := parseInput(input.MustLines("example.txt"))

	got := grid.Point{R: solveFor("SHOVEL", rules, row), C: solveFor("SHOVEL", rules, col)}
	if want := (grid.Point{R: 10185, C: 13797}); got != want {
		t.Errorf("SHOVEL = %v, want %v", got, want)
	}
}

func TestSolveForPanicsWhenNotFixed(t *testing.T) {
	rules := parseInput([]string{
		"K is at 10,0",
		"A is +1,+0 from B",
	})

	defer func() {
		if recover() == nil {
			t.Error("solveFor(A) did not panic, but A is not fixed")
		}
	}()
	solveFor("A", rules, row)
}
