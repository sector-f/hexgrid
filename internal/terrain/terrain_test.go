package terrain

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestDrainageVisitsOutletsFirst(t *testing.T) {
	m := &Heightmap{w: 4, h: 3, v: []float64{
		0.9, 0.8, 0.7, 0.9,
		0.6, 0.2, 0.5, 0.4,
		0.9, 0.8, 0.7, 0.9,
	}}
	outlet := make([]bool, len(m.v))
	outlet[4] = true
	order, receiver := m.drainage(outlet)
	position := make(map[int]int)
	for i, pixel := range order {
		position[pixel] = i
	}
	if len(order) != len(m.v) || order[0] != 4 {
		t.Fatalf("order = %v, want every pixel, starting with the outlet 4", order)
	}
	for i, r := range receiver {
		if i == 4 {
			if r != -1 {
				t.Errorf("the outlet drains into %d, want -1", r)
			}
			continue
		}
		if position[r] >= position[i] {
			t.Errorf("pixel %d drains into %d, which the flood reaches later", i, r)
		}
	}
	// Pixel 5 lies in a pit, so its water runs back along the flood to the
	// outlet.
	if receiver[5] != 4 {
		t.Errorf("the pit drains into %d, want the outlet 4", receiver[5])
	}
}

func TestFloodQueuePopsLowestFirst(t *testing.T) {
	var q FloodQueue[string]
	q.Push("b", 2)
	q.Push("a", 1)
	q.Push("c", 2)
	var got []string
	for q.Len() > 0 {
		value, _ := q.Pop()
		got = append(got, value)
	}
	if want := []string{"a", "b", "c"}; len(got) != 3 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// TestFloodQueueSortsLikeAStableSort mixes pushes and pops of levels that often repeat.
func TestFloodQueueSortsLikeAStableSort(t *testing.T) {
	type entry struct {
		value int
		level float64
	}
	rng := rand.New(rand.NewPCG(1, 2))
	var q FloodQueue[int]
	var want []entry // in the order in which the queue must return them
	for i := range 5000 {
		if q.Len() == 0 || rng.IntN(5) < 3 {
			level := float64(rng.IntN(40))
			q.Push(i, level)
			at := len(want)
			for at > 0 && want[at-1].level > level {
				at--
			}
			want = slices.Insert(want, at, entry{i, level})
			continue
		}
		value, level := q.Pop()
		if got := (entry{value, level}); got != want[0] {
			t.Fatalf("step %d: Pop returned %+v, want %+v", i, got, want[0])
		}
		want = want[1:]
	}
	if q.Len() != len(want) {
		t.Errorf("the queue holds %d values, want %d", q.Len(), len(want))
	}
}
