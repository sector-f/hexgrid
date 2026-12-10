package latticepath

import (
	"slices"
	"testing"

	"github.com/sector-f/hexgrid"
)

func TestDirectionsAreNeighborsInOrder(t *testing.T) {
	for i, d := range Directions {
		if d.DistanceTo(hexgrid.GridPosition{}) != 1 {
			t.Errorf("direction %d (%v) is not a neighbor offset", i, d)
		}
		if next := Direction(i + 1); d.DistanceTo(next) != 1 {
			t.Errorf("directions %d and %d are not 60 degrees apart", i, i+1)
		}
		if opposite := Direction(i + 3); d.Add(opposite) != (hexgrid.GridPosition{}) {
			t.Errorf("direction %d plus direction %d is not zero", i, i+3)
		}
		if got, ok := DirectionIndex(d); !ok || got != i {
			t.Errorf("DirectionIndex(%v) = %d, %v; want %d, true", d, got, ok, i)
		}
	}
	if Direction(-1) != Directions[5] || Direction(7) != Directions[1] {
		t.Error("Direction does not wrap around")
	}
	if _, ok := DirectionIndex(hexgrid.GridPosition{Q: 2, R: 0}); ok {
		t.Error("DirectionIndex accepted an offset of two steps")
	}
}

func TestCompressPath(t *testing.T) {
	path := []hexgrid.GridPosition{{Q: 0, R: 0}, {Q: 1, R: 0}, {Q: 2, R: 0}, {Q: 2, R: 1}, {Q: 2, R: 2}, {Q: 3, R: 1}}
	want := []hexgrid.GridPosition{{Q: 2, R: 0}, {Q: 2, R: 2}, {Q: 3, R: 1}}
	if got := CompressPath(path); !slices.Equal(got, want) {
		t.Errorf("CompressPath = %v, want %v", got, want)
	}
}
