package coloring

import (
	"slices"
	"testing"
)

func TestGreedySeparatesNeighbors(t *testing.T) {
	// The areas form a row, so each touches the one before it.
	row := func(a, b int) bool { return a-b == 1 || b-a == 1 }
	if got, want := Greedy(5, 3, row), []int{0, 1, 0, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("Greedy = %v, want %v", got, want)
	}
}

func TestGreedyReusesTheRarestColor(t *testing.T) {
	// Every area touches every other, so the colors run out.
	all := func(a, b int) bool { return true }
	if got, want := Greedy(5, 2, all), []int{0, 1, 0, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("Greedy = %v, want %v", got, want)
	}
}
