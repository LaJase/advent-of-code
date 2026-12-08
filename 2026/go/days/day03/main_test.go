package day03_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/2026/go/days/day03"
	"github.com/LaJase/advent-of-code/shared/go/input"
)

func TestPart1(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want string
	}{
		{"corners", []string{"#...#", ".....", ".....", ".....", "#...#"}, "1"},
		{"offset", []string{".#..#", ".....", ".....", ".#..#", "....."}, "1"},
		{"small", []string{".....", ".....", ".##..", ".##..", "....."}, "1"},
		{"noisy", []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, "1"},
		{"nested", []string{"#..#", ".##.", ".##.", "#..#"}, "2"},
		{"shared corner", []string{"#...#", ".....", "..#.#", ".....", "#.#.#"}, "2"},
		{"spread", []string{"#...#..", ".......", "..#...#", ".......", "#...#..", ".......", "..#...#"}, "2"},
		{"two small", []string{".##..", ".##.#", ".....", "#.##.", "..##."}, "2"},
		{"example.txt", input.MustLines("example.txt"), "5"},
		{"full", []string{"#####", "#####", "#####", "#####", "#####"}, "30"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day03.Part1(tt.grid); got != tt.want {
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
		{"axis aligned", []string{"#...#", ".....", ".....", ".....", "#...#"}, "1"},
		{"tilted", []string{".#...", "....#", ".....", "#....", "...#."}, "1"},
		{"diamond", []string{"..#..", ".....", "#...#", ".....", "..#.."}, "1"},
		{"wide tilted", []string{"....#..", ".......", "#......", ".......", "......#", ".......", "..#...."}, "1"},
		{"lattice", []string{"#..#..#", ".......", ".......", "#..#..#", ".......", ".......", "#..#..#"}, "6"},
		{"rotated lattice", []string{"..#....", "....#..", ".#....#", "...#...", "#....#.", "..#....", "....#.."}, "6"},
		{"noisy", []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"}, "5"},
		{"full", []string{"#######", "#######", "#######", "#######", "#######", "#######", "#######"}, "196"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := day03.Part2(tt.grid); got != tt.want {
				t.Errorf("Part2() = %q, want %q", got, tt.want)
			}
		})
	}
}
