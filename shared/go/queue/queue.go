// Package queue provides a generic FIFO queue.
package queue

// Queue is a FIFO queue; the zero value is ready to use.
type Queue[T any] struct {
	items []T
	head  int
}

// Push adds value at the back of the queue.
func (q *Queue[T]) Push(value T) {
	q.items = append(q.items, value)
}

// Pop removes and returns the element at the front of the queue. It returns
// the zero value of T and false if the queue is empty.
func (q *Queue[T]) Pop() (T, bool) {
	var zero T
	if q.IsEmpty() {
		return zero, false
	}

	value := q.items[q.head]
	q.items[q.head] = zero // let the GC reclaim what the element points to
	q.head++

	switch {
	case q.head == len(q.items):
		q.items = q.items[:0]
		q.head = 0
	case 2*q.head >= len(q.items):
		n := copy(q.items, q.items[q.head:])
		clear(q.items[n:])
		q.items = q.items[:n]
		q.head = 0
	}

	return value, true
}

// Peek returns the element at the front of the queue without removing it.
// It returns the zero value of T and false if the queue is empty.
func (q *Queue[T]) Peek() (T, bool) {
	if q.IsEmpty() {
		var zero T
		return zero, false
	}
	return q.items[q.head], true
}

// Len returns the number of elements in the queue.
func (q *Queue[T]) Len() int {
	return len(q.items) - q.head
}

// IsEmpty reports whether the queue holds no element.
func (q *Queue[T]) IsEmpty() bool {
	return q.Len() == 0
}
