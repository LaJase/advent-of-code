package grid_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/grid"
)

func TestAdd(t *testing.T) {
	got := grid.Point{2, 3}.Add(grid.Point{-1, 1})
	if want := (grid.Point{1, 4}); got != want {
		t.Errorf("Add() = %v, want %v", got, want)
	}
}

func TestSub(t *testing.T) {
	p, q := grid.Point{2, 3}, grid.Point{-1, 1}
	got := p.Sub(q)
	if want := (grid.Point{3, 2}); got != want {
		t.Errorf("Sub() = %v, want %v", got, want)
	}
	if q.Add(got) != p {
		t.Errorf("q.Add(p.Sub(q)) = %v, want %v", q.Add(got), p)
	}
}

func TestParsePoint(t *testing.T) {
	tests := map[string]grid.Point{
		"10,20":    {R: 10, C: 20},
		"+17,-161": {R: 17, C: -161},
		"-0,+0":    {R: 0, C: 0},
	}

	for s, want := range tests {
		if got := grid.ParsePoint(s); got != want {
			t.Errorf("ParsePoint(%q) = %v, want %v", s, got, want)
		}
	}
}

func TestParsePointPanics(t *testing.T) {
	for _, s := range []string{"", "10", "10;20", "a,b"} {
		t.Run(s, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Errorf("ParsePoint(%q) did not panic", s)
				}
			}()
			grid.ParsePoint(s)
		})
	}
}

func TestDirs(t *testing.T) {
	tests := map[string]struct {
		dirs []grid.Point
		want int
	}{
		"Dirs4": {grid.Dirs4, 4},
		"Dirs8": {grid.Dirs8, 8},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if len(tt.dirs) != tt.want {
				t.Fatalf("len = %d, want %d", len(tt.dirs), tt.want)
			}
			seen := make(map[grid.Point]bool)
			for _, d := range tt.dirs {
				if d == (grid.Point{}) {
					t.Errorf("contains the zero offset")
				}
				if d.R < -1 || d.R > 1 || d.C < -1 || d.C > 1 {
					t.Errorf("%v is not a neighbor offset", d)
				}
				if seen[d] {
					t.Errorf("%v appears twice", d)
				}
				seen[d] = true
			}
		})
	}
}

func TestParse(t *testing.T) {
	lines := []string{"@.", ".@"}
	g := grid.Parse(lines)

	if len(g) != 2 || string(g[0]) != "@." || string(g[1]) != ".@" {
		t.Fatalf("Parse() = %q, want %q", g, lines)
	}

	g[0][0] = '.'
	if lines[0] != "@." {
		t.Errorf("modifying the grid changed the input: %q", lines[0])
	}
}

func TestInBounds(t *testing.T) {
	g := grid.Parse([]string{"abc", "de"})

	tests := []struct {
		name string
		p    grid.Point
		want bool
	}{
		{"top-left corner", grid.Point{0, 0}, true},
		{"end of first row", grid.Point{0, 2}, true},
		{"end of short row", grid.Point{1, 1}, true},
		{"past short row", grid.Point{1, 2}, false},
		{"above", grid.Point{-1, 0}, false},
		{"left", grid.Point{0, -1}, false},
		{"below", grid.Point{2, 0}, false},
		{"right", grid.Point{0, 3}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := grid.InBounds(g, tt.p); got != tt.want {
				t.Errorf("InBounds(%v) = %v, want %v", tt.p, got, tt.want)
			}
		})
	}

	if grid.InBounds(nil, grid.Point{0, 0}) {
		t.Errorf("InBounds on an empty grid = true, want false")
	}
}
