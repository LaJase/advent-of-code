// Package day02 solves https://adventofcode.com/2025/day/2
package day02

import (
	"strconv"
	"strings"

	"github.com/LaJase/advent-of-code/shared/go/cast"
)

// Part1 solves the first part of the puzzle.
func Part1(input []string) string {
	result := 0
	for p := range strings.SplitSeq(input[0], ",") {
		a, b, _ := strings.Cut(p, "-")
		start, end := cast.ToInt(a), cast.ToInt(b)

		for n := start; n <= end; n++ {
			seq := cast.ToString(n)
			half := len(seq) / 2
			if len(seq)%2 == 0 && seq[:half] == seq[half:] {
				result += n
			}
		}

		// Another solution could be to use the method sumInvalid, but I found it by reading solutions
		// result += sumInvalid(start, end)
	}

	return strconv.Itoa(result)
}

func sumInvalid(start, end int) int {
	sum := 0
	for k, pow := 1, 10; pow/10 <= end; k, pow = k+1, pow*10 {
		m := pow + 1                     // 11, 101, 1001...
		lo := max(pow/10, (start+m-1)/m) // h ≥ 10^(k-1) et h×m ≥ start
		hi := min(pow-1, end/m)          // h < 10^k     et h×m ≤ end
		for h := lo; h <= hi; h++ {
			sum += h * m
		}
	}
	return sum
}

// Part2 solves the second part of the puzzle.
func Part2(input []string) string {
	result := 0
	for p := range strings.SplitSeq(input[0], ",") {
		a, b, _ := strings.Cut(p, "-")
		start, end := cast.ToInt(a), cast.ToInt(b)

		for n := start; n <= end; n++ {
			s := cast.ToString(n)
			lens := len(s)
			for l := 1; l <= lens/2; l++ {
				if lens%l == 0 && strings.Repeat(s[:l], lens/l) == s {
					result += n
					break
				}
			}
		}
	}

	return strconv.Itoa(result)
}
