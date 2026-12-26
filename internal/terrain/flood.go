package terrain

// FloodQueue is the priority queue of a priority flood, which always spreads
// next from the lowest place that it has reached. Pop returns the value with
// the lowest level first. Among values with the same level, it returns the
// value that was pushed first, so that the flood is deterministic. The zero
// value is an empty queue.
type FloodQueue[T any] struct {
	items  []floodItem[T] // a binary heap
	pushed int
}

func (q *FloodQueue[T]) Push(value T, level float64) {
	item := floodItem[T]{value: value, level: level, order: q.pushed}
	q.pushed++
	q.items = append(q.items, item)
	i := len(q.items) - 1
	for i > 0 {
		parent := (i - 1) / 2
		if !item.before(&q.items[parent]) {
			break
		}
		q.items[i] = q.items[parent]
		i = parent
	}
	q.items[i] = item
}

func (q *FloodQueue[T]) Pop() (value T, level float64) {
	first := q.items[0]
	last := len(q.items) - 1
	item := q.items[last]
	q.items = q.items[:last]
	if last == 0 {
		return first.value, first.level
	}
	i := 0
	for {
		child := 2*i + 1
		if child >= last {
			break
		}
		if child+1 < last && q.items[child+1].before(&q.items[child]) {
			child++
		}
		if !q.items[child].before(&item) {
			break
		}
		q.items[i] = q.items[child]
		i = child
	}
	q.items[i] = item
	return first.value, first.level
}

func (q *FloodQueue[T]) Len() int { return len(q.items) }

type floodItem[T any] struct {
	value T
	level float64
	order int
}

// before reports whether the queue returns a before b.
func (a *floodItem[T]) before(b *floodItem[T]) bool {
	return a.level < b.level || a.level == b.level && a.order < b.order
}
