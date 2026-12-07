// Package graph provides an undirected, unweighted graph of int nodes.
package graph

import (
	"maps"
	"slices"
)

// Graph is an undirected, unweighted graph without self-loops.
// Each edge is stored in both directions: g[a][b] and g[b][a].
type Graph map[int]map[int]bool

// New returns an empty graph.
func New() Graph {
	return make(Graph)
}

// AddNode adds n to the graph. It does nothing if n already exists.
func (g Graph) AddNode(n int) {
	if g[n] == nil {
		g[n] = make(map[int]bool)
	}
}

// RemoveNode removes n and all the edges connected to it.
func (g Graph) RemoveNode(n int) {
	for neighbor := range g[n] {
		delete(g[neighbor], n)
	}
	delete(g, n)
}

// HasNode reports whether n is in the graph.
func (g Graph) HasNode(n int) bool {
	_, ok := g[n]
	return ok
}

// AddEdge adds an edge between a and b, creating the nodes if needed.
// Self-loops (a == b) are ignored: only the node is added.
func (g Graph) AddEdge(a, b int) {
	g.AddNode(a)
	g.AddNode(b)
	if a == b {
		return
	}
	g[a][b] = true
	g[b][a] = true
}

// RemoveEdge removes the edge between a and b, if any.
func (g Graph) RemoveEdge(a, b int) {
	delete(g[a], b)
	delete(g[b], a)
}

// HasEdge reports whether a and b are connected.
func (g Graph) HasEdge(a, b int) bool {
	return g[a][b]
}

// Neighbors returns the neighbors of n, in no particular order.
func (g Graph) Neighbors(n int) []int {
	return slices.Collect(maps.Keys(g[n]))
}

// Nodes returns all the nodes, in no particular order.
func (g Graph) Nodes() []int {
	return slices.Collect(maps.Keys(g))
}

// Degree returns the number of neighbors of n.
func (g Graph) Degree(n int) int {
	return len(g[n])
}

// Order returns the number of nodes.
func (g Graph) Order() int {
	return len(g)
}

// Size returns the number of edges.
func (g Graph) Size() int {
	size := 0
	for _, neighbors := range g {
		size += len(neighbors)
	}
	return size / 2 // each edge is stored twice
}

// Clear removes all the nodes and edges.
func (g Graph) Clear() {
	clear(g)
}

// Clone returns a deep copy of the graph.
func (g Graph) Clone() Graph {
	c := make(Graph, len(g))
	for n, neighbors := range g {
		c[n] = maps.Clone(neighbors)
	}
	return c
}
