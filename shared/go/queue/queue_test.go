package queue_test

import (
	"testing"

	"github.com/LaJase/advent-of-code/shared/go/queue"
)

func TestFIFO(t *testing.T) {
	var q queue.Queue[int]
	for i := range 5 {
		q.Push(i)
	}
	if got := q.Len(); got != 5 {
		t.Fatalf("Len() = %d, want 5", got)
	}
	for want := range 5 {
		got, ok := q.Pop()
		if !ok || got != want {
			t.Fatalf("Pop() = %d, %v, want %d, true", got, ok, want)
		}
	}
	if !q.IsEmpty() {
		t.Errorf("IsEmpty() = false after popping everything, want true")
	}
}

func TestEmpty(t *testing.T) {
	var q queue.Queue[string]
	if got, ok := q.Pop(); ok || got != "" {
		t.Errorf("Pop() on empty queue = %q, %v, want \"\", false", got, ok)
	}
	if got, ok := q.Peek(); ok || got != "" {
		t.Errorf("Peek() on empty queue = %q, %v, want \"\", false", got, ok)
	}
	if !q.IsEmpty() || q.Len() != 0 {
		t.Errorf("IsEmpty(), Len() = %v, %d, want true, 0", q.IsEmpty(), q.Len())
	}
}

func TestPeek(t *testing.T) {
	var q queue.Queue[int]
	q.Push(7)
	q.Push(8)
	for range 2 {
		if got, ok := q.Peek(); !ok || got != 7 {
			t.Fatalf("Peek() = %d, %v, want 7, true", got, ok)
		}
	}
	if got := q.Len(); got != 2 {
		t.Errorf("Len() after Peek = %d, want 2", got)
	}
}

// TestInterleaved mixes pushes and pops so that the queue goes through the
// "empty again" reset and the compaction, and checks the order against a
// plain slice.
func TestInterleaved(t *testing.T) {
	var q queue.Queue[int]
	var want []int
	next := 0
	// Each step pushes push elements then pops pop of them.
	steps := []struct{ push, pop int }{
		{1, 1}, {3, 1}, {1, 2}, {10, 3}, {0, 4}, {5, 8}, {2, 0}, {0, 2},
	}
	for _, s := range steps {
		for range s.push {
			q.Push(next)
			want = append(want, next)
			next++
		}
		for range s.pop {
			got, ok := q.Pop()
			if !ok || got != want[0] {
				t.Fatalf("Pop() = %d, %v, want %d, true", got, ok, want[0])
			}
			want = want[1:]
		}
		if q.Len() != len(want) {
			t.Fatalf("Len() = %d, want %d", q.Len(), len(want))
		}
	}
}

// TestNoAllocSteadyState checks that a queue whose size stays bounded reuses
// its array instead of allocating on every Push.
func TestNoAllocSteadyState(t *testing.T) {
	var q queue.Queue[int]
	for i := range 8 {
		q.Push(i)
	}
	allocs := testing.AllocsPerRun(1000, func() {
		v, _ := q.Pop()
		q.Push(v)
	})
	if allocs != 0 {
		t.Errorf("Pop+Push allocates %v times per run, want 0", allocs)
	}

	var single queue.Queue[int]
	single.Push(0)
	allocs = testing.AllocsPerRun(1000, func() {
		v, _ := single.Pop()
		single.Push(v)
	})
	if allocs != 0 {
		t.Errorf("Pop+Push on a 1-element queue allocates %v times per run, want 0", allocs)
	}
}
