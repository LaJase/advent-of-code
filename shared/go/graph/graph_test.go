package graph_test

import (
	"slices"
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/graph"
)

func TestNew(t *testing.T) {
	g := graph.New()

	if g == nil {
		t.Fatal("expected initialized graph")
	}
	if g.Order() != 0 {
		t.Fatalf("expected 0 nodes, got %d", g.Order())
	}
}

func TestAddNode(t *testing.T) {
	g := graph.New()

	g.AddNode(1)
	g.AddNode(1)

	if !g.HasNode(1) {
		t.Fatal("expected node 1 to exist")
	}
	if g.Order() != 1 {
		t.Fatalf("expected 1 node, got %d", g.Order())
	}
}

func TestAddEdge(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)

	if !g.HasEdge(1, 2) || !g.HasEdge(2, 1) {
		t.Fatal("expected edge 1 -- 2 to exist in both directions")
	}
	if !g.HasNode(1) || !g.HasNode(2) {
		t.Fatal("expected both nodes to exist")
	}
	if g.Size() != 1 {
		t.Fatalf("expected 1 edge, got %d", g.Size())
	}

	g.AddEdge(2, 1)

	if g.Size() != 1 {
		t.Fatalf("expected 1 edge after duplicate insertion, got %d", g.Size())
	}
}

func TestAddEdgeIgnoresSelfLoop(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 1)
	g.AddEdge(1, 2)

	if g.HasEdge(1, 1) {
		t.Fatal("expected self-loop to be ignored")
	}
	if !g.HasNode(1) {
		t.Fatal("expected node 1 to exist")
	}
	if g.Size() != 1 {
		t.Fatalf("expected 1 edge, got %d", g.Size())
	}
}

func TestRemoveEdge(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.RemoveEdge(1, 2)

	if g.HasEdge(1, 2) || g.HasEdge(2, 1) {
		t.Fatal("expected edge to be removed in both directions")
	}

	g.RemoveEdge(1, 3) // missing edge: must not panic
}

func TestRemoveNode(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.AddEdge(2, 3)
	g.AddEdge(2, 4)

	g.RemoveNode(2)

	if g.HasNode(2) {
		t.Fatal("expected node 2 to be removed")
	}
	for _, n := range []int{1, 3, 4} {
		if g.HasEdge(n, 2) || g.HasEdge(2, n) {
			t.Fatalf("expected edge %d -- 2 to be removed", n)
		}
		if g.Degree(n) != 0 {
			t.Fatalf("expected node %d to have no neighbors, got %d", n, g.Degree(n))
		}
	}

	g.RemoveNode(42) // missing node: must not panic
}

func TestNeighbors(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.AddEdge(1, 3)

	got := g.Neighbors(1)
	slices.Sort(got)

	if want := []int{2, 3}; !slices.Equal(got, want) {
		t.Fatalf("Neighbors(1) = %v, want %v", got, want)
	}
}

func TestNodes(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.AddNode(3)

	got := g.Nodes()
	slices.Sort(got)

	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Fatalf("Nodes() = %v, want %v", got, want)
	}
}

func TestDegree(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.AddEdge(1, 3)
	g.AddEdge(2, 3)

	if g.Degree(1) != 2 {
		t.Fatalf("expected degree 2, got %d", g.Degree(1))
	}
}

func TestClone(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.AddEdge(2, 3)
	g.AddNode(5)

	c := g.Clone()

	if c.Size() != g.Size() || c.Order() != g.Order() {
		t.Fatal("expected clone to have the same structure")
	}

	c.AddEdge(3, 4)
	c.RemoveEdge(1, 2)

	if g.HasNode(4) || !g.HasEdge(1, 2) {
		t.Fatal("expected original graph to remain unchanged")
	}
}

func TestClear(t *testing.T) {
	g := graph.New()

	g.AddEdge(1, 2)
	g.AddEdge(2, 3)

	g.Clear()

	if g.Order() != 0 || g.Size() != 0 {
		t.Fatal("expected graph to be empty")
	}
}
