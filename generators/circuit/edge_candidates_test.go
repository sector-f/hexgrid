package circuit

import (
	"math/rand"
	"slices"
	"testing"
)

func TestEdgeCandidatesListsPreferredEdgesBeforeFallbacks(t *testing.T) {
	components := []placedComponent{
		{hexComponent: hexComponent{Index: 0}, Q: 0, R: 0},
		{hexComponent: hexComponent{Index: 1}, Q: 2, R: 1},
		{hexComponent: hexComponent{Index: 2}, Q: 0, R: 3}, // shares an axis with 0 and 1
		{hexComponent: hexComponent{Index: 3}, Q: 3, R: 2},
		{hexComponent: hexComponent{Index: 4}, Q: 12, R: 0}, // too far from every component
	}
	// {1, 0} repeats {0, 1}. The pair {0, 2} is not an eligible fallback, but the
	// router must keep it because it is a preferred edge.
	preferred := [][2]int{{1, 0}, {0, 1}, {0, 2}}
	wantPreferred := [][2]int{{0, 1}, {0, 2}}
	wantFallbacks := [][2]int{{0, 3}, {1, 3}, {2, 3}}

	compare := func(a, b [2]int) int { return slices.Compare(a[:], b[:]) }
	for seed := int64(0); seed < 20; seed++ {
		rt := newRouter(DefaultOptions(), components, preferred, 0, rand.New(rand.NewSource(seed)))
		got := rt.edgeCandidates()
		if len(got) != len(wantPreferred)+len(wantFallbacks) {
			t.Fatalf("seed %d: candidates = %v, want %d pairs", seed, got, len(wantPreferred)+len(wantFallbacks))
		}
		first, rest := got[:len(wantPreferred)], got[len(wantPreferred):]
		slices.SortFunc(first, compare)
		slices.SortFunc(rest, compare)
		if !slices.Equal(first, wantPreferred) {
			t.Errorf("seed %d: preferred candidates = %v, want %v", seed, first, wantPreferred)
		}
		if !slices.Equal(rest, wantFallbacks) {
			t.Errorf("seed %d: fallback candidates = %v, want %v", seed, rest, wantFallbacks)
		}
	}
}
