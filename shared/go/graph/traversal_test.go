package graph_test

import (
	"slices"
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/graph"
)

// newGraph builds a graph from a list of edges.
func newGraph(edges ...[2]int) graph.Graph {
	g := graph.New()
	for _, e := range edges {
		g.AddEdge(e[0], e[1])
	}
	return g
}

func TestBFSMissingStart(t *testing.T) {
	g := newGraph([2]int{1, 2})

	if got := g.BFS(42); got != nil {
		t.Fatalf("BFS(42) = %v, want nil", got)
	}
}

func TestBFSIsolatedNode(t *testing.T) {
	g := graph.New()
	g.AddNode(1)

	if got, want := g.BFS(1), []int{1}; !slices.Equal(got, want) {
		t.Fatalf("BFS(1) = %v, want %v", got, want)
	}
}

func TestBFSLine(t *testing.T) {
	// 1 - 2 - 3 - 4: only one possible order.
	g := newGraph([2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4})

	if got, want := g.BFS(1), []int{1, 2, 3, 4}; !slices.Equal(got, want) {
		t.Fatalf("BFS(1) = %v, want %v", got, want)
	}
	// From the middle, 2 and 4 are both at distance 1, in any order.
	got := g.BFS(3)
	if len(got) != 4 || got[0] != 3 || got[3] != 1 ||
		!slices.Equal(slices.Sorted(slices.Values(got[1:3])), []int{2, 4}) {
		t.Fatalf("BFS(3) = %v, want [3 {2 4} 1]", got)
	}
}

func TestBFSVisitsByLevel(t *testing.T) {
	//     1
	//    / \
	//   2   3
	//  / \   \
	// 4   5   6
	g := newGraph(
		[2]int{1, 2}, [2]int{1, 3},
		[2]int{2, 4}, [2]int{2, 5}, [2]int{3, 6},
	)

	got := g.BFS(1)

	// The order inside a level depends on map iteration, so compare
	// each level as a sorted set.
	levels := [][]int{{1}, {2, 3}, {4, 5, 6}}
	i := 0
	for _, want := range levels {
		if i+len(want) > len(got) {
			t.Fatalf("BFS(1) = %v, too short", got)
		}
		level := slices.Sorted(slices.Values(got[i : i+len(want)]))
		if !slices.Equal(level, want) {
			t.Fatalf("BFS(1) = %v, level %v expected at position %d", got, want, i)
		}
		i += len(want)
	}
	if i != len(got) {
		t.Fatalf("BFS(1) = %v, unexpected extra nodes", got)
	}
}

func TestBFSCycleVisitsEachNodeOnce(t *testing.T) {
	// 1 - 2
	// |   |
	// 4 - 3
	g := newGraph([2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 1})

	got := g.BFS(1)

	if got[0] != 1 || got[len(got)-1] != 3 {
		t.Fatalf("BFS(1) = %v, want 1 first and 3 last", got)
	}
	if sorted, want := slices.Sorted(slices.Values(got)), []int{1, 2, 3, 4}; !slices.Equal(sorted, want) {
		t.Fatalf("BFS(1) = %v, want each of %v exactly once", got, want)
	}
}

func TestBFSIgnoresOtherComponents(t *testing.T) {
	// 1 - 2   and   3 - 4: nodes 3 and 4 are unreachable from 1.
	g := newGraph([2]int{1, 2}, [2]int{3, 4})

	if got, want := g.BFS(1), []int{1, 2}; !slices.Equal(got, want) {
		t.Fatalf("BFS(1) = %v, want %v", got, want)
	}
}
