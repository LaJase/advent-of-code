package day01_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2023/go/days/day01"
	"github.com/LaJase/advent-of-code/2023/go/pkg"
)

func TestPartOne(t *testing.T) {
	t.Parallel()

	input := pkg.LoadInputLines("day01_example_1.txt")
	expectedResult := 142
	result := day01.Part1(input)

	if result != expectedResult {
		t.Errorf("expected result was %d, but got %d instead", expectedResult, result)
	}
}

func TestPartTwo(t *testing.T) {
	t.Parallel()

	input := pkg.LoadInputLines("day01_example_2.txt")
	expectedResult := 281
	result := day01.Part2(input)

	if result != expectedResult {
		t.Errorf("expected result was %d, but got %d instead", expectedResult, result)
	}
}
