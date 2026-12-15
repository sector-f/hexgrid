package terrain

import (
	"cmp"
	"container/heap"
)

// FloodQueue is the priority queue of a priority flood, which always spreads
// next from the lowest place that it has reached. Pop returns the value with
// the lowest level first. Among values with the same level, it returns the
// value that was pushed first, so that the flood is deterministic. The zero
// value is an empty queue.
type FloodQueue[T any] struct {
	items  floodHeap[T]
	pushed int
}

func (q *FloodQueue[T]) Push(value T, level float64) {
	heap.Push(&q.items, floodItem[T]{value: value, level: level, order: q.pushed})
	q.pushed++
}

func (q *FloodQueue[T]) Pop() (value T, level float64) {
	item := heap.Pop(&q.items).(floodItem[T])
	return item.value, item.level
}

func (q *FloodQueue[T]) Len() int { return len(q.items) }

type floodItem[T any] struct {
	value T
	level float64
	order int
}

// floodHeap implements heap.Interface for FloodQueue.
type floodHeap[T any] []floodItem[T]

func (h floodHeap[T]) Len() int { return len(h) }
func (h floodHeap[T]) Less(i, j int) bool {
	return cmp.Or(cmp.Compare(h[i].level, h[j].level), cmp.Compare(h[i].order, h[j].order)) < 0
}
func (h floodHeap[T]) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *floodHeap[T]) Push(x any)   { *h = append(*h, x.(floodItem[T])) }
func (h *floodHeap[T]) Pop() any {
	old := *h
	item := old[len(old)-1]
	*h = old[:len(old)-1]
	return item
}
