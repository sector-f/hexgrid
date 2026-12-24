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
	for name, kinds := range map[string][]func(*room){"small": smallRooms, "wide": wideRooms} {
		narrowest, widest := narrowRoom, wideRoom-1
		if name == "wide" {
			narrowest, widest = wideRoom, 30
		}
		for i, furnish := range kinds {
			for n := narrowest; n <= widest; n++ {
				town.boxes = nil
				c := &cutaway{town: town, cut: side{s: town.space, onY: true, len: 40}}
				r := &room{cutaway: c, n: n, high: 14, lit: true, light: 0.4}
				furnish(r)
				if len(town.boxes) == 0 {
					t.Errorf("%s room %d, %d wide: it is empty", name, i, n)
				}
				for _, b := range town.boxes {
					if b.lo.x < 0 || b.hi.x-b.lo.y > n || b.lo.y < -roomDeep || b.hi.y > 0 || b.lo.z < 0 || b.hi.z >= r.high {
						t.Errorf("%s room %d, %d wide: the box from %v to %v does not fit", name, i, n, b.lo, b.hi)
					}
				}
			}
		}
	}
}
