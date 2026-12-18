package motherboard

import "container/heap"

// queue is a priority queue that pops the entry with the lowest priority, and
// among equal priorities, the entry that was pushed first, so that the output
// does not depend on the internals of container/heap.
type queue[T any] struct {
	entries []queueEntry[T]
	pushed  int
}

type queueEntry[T any] struct {
	priority float64
	order    int
	value    T
}

func (q *queue[T]) push(priority float64, value T) {
	heap.Push((*queueHeap[T])(q), queueEntry[T]{priority, q.pushed, value})
	q.pushed++
}

func (q *queue[T]) pop() (float64, T) {
	e := heap.Pop((*queueHeap[T])(q)).(queueEntry[T])
	return e.priority, e.value
}

func (q *queue[T]) Len() int { return len(q.entries) }

// queueHeap implements heap.Interface for queue, so that queue itself shows
// only push, pop, and Len.
type queueHeap[T any] queue[T]

func (h *queueHeap[T]) Len() int { return len(h.entries) }
func (h *queueHeap[T]) Less(i, j int) bool {
	a, b := h.entries[i], h.entries[j]
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	return a.order < b.order
}
func (h *queueHeap[T]) Swap(i, j int) { h.entries[i], h.entries[j] = h.entries[j], h.entries[i] }
func (h *queueHeap[T]) Push(x any)    { h.entries = append(h.entries, x.(queueEntry[T])) }
func (h *queueHeap[T]) Pop() any {
	last := h.entries[len(h.entries)-1]
	h.entries = h.entries[:len(h.entries)-1]
	return last
}
