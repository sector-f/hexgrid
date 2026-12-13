package sigil

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/sector-f/hexgrid/internal/latticepath"
)

// TestBranchesFollowTheirTrunks checks that every branch leaves through the
// start side of a trunk, follows the trunk to its split, and turns 60 degrees
// there, and that the lines through each shared side fit within the side.
func TestBranchesFollowTheirTrunks(t *testing.T) {
	for _, symmetry := range []string{SymmetryD6, SymmetryD3, SymmetryMirror} {
		for seed := range int64(3) {
			t.Run(fmt.Sprintf("%s/seed=%d", symmetry, seed), func(t *testing.T) {
				o := DefaultOptions()
				o.Symmetry = symmetry
				o.ComponentGroups = 12
				o.ComponentBranchGroups, o.PadBranchGroups, o.Overgrowth = 8, 8, 1
				b, err := buildSigil(t.Context(), o, rand.New(rand.NewSource(seed)))
				if err != nil {
					t.Fatal(err)
				}

				branches := 0
				for _, c := range b.connections {
					if c.split == 0 {
						continue
					}
					branches++
					trunk := slices.IndexFunc(b.connections, func(other connection) bool {
						return other.split == 0 && startSide(other.path) == startSide(c.path)
					})
					if trunk < 0 {
						t.Errorf("the branch from %v has no trunk", c.path[0])
						continue
					}
					trunkPath := b.connections[trunk].path
					if len(trunkPath) <= c.split+1 || !slices.Equal(trunkPath[:c.split+1], c.path[:c.split+1]) {
						t.Errorf("the branch from %v does not follow its trunk to the split", c.path[0])
						continue
					}
					in, _ := latticepath.DirectionIndex(c.path[c.split].Sub(c.path[c.split-1]))
					out, _ := latticepath.DirectionIndex(c.path[c.split+1].Sub(c.path[c.split]))
					if turn := (out - in + 6) % 6; turn != 1 && turn != 5 {
						t.Errorf("the branch from %v turns %d sixths of a turn at its split, want 1 or 5", c.path[0], turn)
					}
				}
				if branches == 0 {
					t.Error("the sigil has no branches")
				}

				shared := make(map[side]int)
				for _, c := range b.connections {
					shared[startSide(c.path)]++
				}
				at := b.liveComponents()
				for s, lines := range b.sideLines() {
					if shared[s] < 2 {
						continue
					}
					if capacity := b.sideCapacity(b.components[at[s.at]].radius); lines > capacity {
						t.Errorf("%d lines leave the component at %v toward %v, which holds %d", lines, s.at, s.toward, capacity)
					}
				}
			})
		}
	}
}
