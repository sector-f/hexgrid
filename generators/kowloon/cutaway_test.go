package kowloon

import "testing"

// TestCutawaySigns checks that only a few signs hang on the outside wall, and that the
// signs in the alleys are not behind the wall on their right.
func TestCutawaySigns(t *testing.T) {
	t.Parallel()
	for _, count := range []int{0, 1, 14, 60} {
		for seed := range int64(20) {
			o := testOptions(PlaceCutaway, seed)
			o.SignCount = count
			w, h := int(o.Width/(o.Pitch*sqrt3)), int(o.Height/o.Pitch)
			town := newTown(o, PlaceCutaway, nil, w, h)
			if town.signCount > count || town.signCount != len(town.signShapes) {
				t.Errorf("seed %d: there are %d signs with %d outlines, want at most %d", seed, town.signCount, len(town.signShapes), count)
			}
			outside := 0
			for _, s := range town.signShapes {
				if s.lo[0] >= 0 { // to the right of the corner
					outside++
				}
			}
			if outside > (count+2)/3 {
				t.Errorf("seed %d: %d of %d signs hang outside", seed, outside, count)
			}
		}
	}
}

// TestCutawayFurnitureIsWhole checks that the wall on the right of a room hides none of
// its furniture, and that nothing sticks out of the room.
func TestCutawayFurnitureIsWhole(t *testing.T) {
	town := emptyTown(false)
	for _, tt := range []struct {
		name                    string
		kinds                   []func(*room)
		narrowest, widest, high int
	}{
		{"small", smallRooms, narrowRoom, wideRoom - 1, 14},
		{"wide", wideRooms, wideRoom, 32, 14},
		{"hall", []func(*room){(*room).hall}, hallRoom, 32, hallHigh},
		{"stairwell", []func(*room){(*room).stairwell}, wellRoom, 32, wellHigh},
	} {
		for i, furnish := range tt.kinds {
			for n := tt.narrowest; n <= tt.widest; n++ {
				town.boxes = nil
				c := &cutaway{town: town, cut: side{s: town.space, onY: true, len: 40}}
				r := &room{cutaway: c, n: n, high: tt.high, lit: true, light: 0.4}
				furnish(r)
				if len(town.boxes) == 0 {
					t.Errorf("%s room %d, %d wide: it is empty", tt.name, i, n)
				}
				for _, b := range town.boxes {
					if b.lo.x < 0 || b.hi.x-b.lo.y > n || b.lo.y < -roomDeep || b.hi.y > 0 || b.lo.z < 0 || b.hi.z >= r.high {
						t.Errorf("%s room %d, %d wide: the box from %v to %v does not fit", tt.name, i, n, b.lo, b.hi)
					}
				}
			}
		}
	}
}

// TestStairsLeadToADoor checks that the whole door at the top of the stairs is visible
// below the ceiling, and that the steps line up with the landing.
func TestStairsLeadToADoor(t *testing.T) {
	const floor = 6
	tw := emptyTown(false)
	c := &cutaway{town: tw, cut: side{s: tw.space, onY: true, len: 40}}
	c.slab(1, -slabThick, 0, cutDeep, -40, 60)
	c.slab(1, 0, wellRoom, roomDeep, floor+wellHigh, floor+wellHigh+slabThick)
	r := &room{cutaway: c, n: wellRoom, z: floor, high: wellHigh, lit: true, light: 0.4}
	stairs := len(tw.boxes)
	r.stairwell()
	for _, b := range tw.boxes[stairs:] {
		if landing := tw.boxes[stairs]; b.lo.y != landing.lo.y || b.hi.y != landing.hi.y {
			t.Errorf("the step from %v to %v does not line up with the landing", b.lo, b.hi)
		}
	}
	tw.look()
	for _, paint := range tw.paint {
		paint()
	}
	tw.settle()
	if want := 2*4 + 2*7; len(tw.lines) != want {
		t.Errorf("the outline of the door has %d visible lines, want %d", len(tw.lines), want)
	}
}
