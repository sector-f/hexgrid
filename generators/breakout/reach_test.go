package breakout

import (
	"math"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// shortOptions returns varied options for a board with short branches.
func shortOptions(seed int64) Options {
	o := DefaultOptions()
	o.Seed = new(seed)
	o.Reach = []float64{0.05, 0.15, 0.25, 0.4, 1, 2.5}[seed%6]
	o.Width, o.Height = 4+float64(seed%7), 4+float64(seed%6)
	o.MaxChips = 1 + int(seed%11)
	o.MinChips = 1
	o.MaxChipSize = 6 + int(seed%13)
	o.MinPadSpacing = 3 + int(seed%4)
	o.MaxPadSpacing = o.MinPadSpacing + 2
	o.FilledChips = seed%2 == 0
	o.CenterChip = seed%4 == 1
	if seed%3 == 0 {
		o.Orientation = "flat"
	}
	return o
}

// TestShortTreesHaveFiveBranches checks that every chip with short branches has a trace
// at five or six of its sides, which makes the outline of the whole tree.
func TestShortTreesHaveFiveBranches(t *testing.T) {
	for seed := range int64(200) {
		d, err := buildBoard(t.Context(), shortOptions(seed))
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		for _, c := range d.chips {
			branches := 0
			for side := range sidesPerChip {
				if d.flow[d.index(c.center.Add(times(latticepath.Direction(side), c.size+1)))] > 0 {
					branches++
				}
			}
			if branches < 5 {
				t.Errorf("seed %d: a chip has %d branches, want at least 5", seed, branches)
			}
		}
	}
}

func TestShortTreesRender(t *testing.T) {
	for seed := range int64(40) {
		o := shortOptions(seed)
		// The rings have the same center as the first chip.
		o.RingCount, o.Scatter, o.AccentShare = 4, 1, 0.5
		if _, err := Generate(o); err != nil {
			t.Errorf("seed %d: %v", seed, err)
		}
	}
}

func TestReachLimitsTheBranches(t *testing.T) {
	farthest := func(reach float64) (far int) {
		o := DefaultOptions()
		o.MinChips, o.MaxChips, o.Seed, o.Reach = 1, 1, new(int64(3)), reach
		d, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range d.cells {
			p := pos{Q: c.Q, R: c.R}
			if d.pads[d.index(p)] != noPad {
				far = max(far, p.DistanceTo(d.chips[0].center)-d.chips[0].size)
			}
		}
		return far
	}
	if short, long := farthest(0.1), farthest(0.4); short > 14 || long < 20 {
		t.Errorf("the branches reach %d and %d steps, want about 8 and 32", short, long)
	}
}

// TestLongReachFillsATallCanvas checks that the branches can grow to the top and the
// bottom of a poster.
func TestLongReachFillsATallCanvas(t *testing.T) {
	for seed := range int64(20) {
		o := DefaultOptions()
		o.Width, o.Height, o.MinPadSpacing, o.MaxPadSpacing = 7, 10, 4, 6
		o.MinChips, o.MaxChips, o.Seed, o.Reach, o.CenterChip = 1, 1, &seed, 2, true
		d, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		top, bottom := o.Height, 0.0
		for _, c := range d.cells {
			if d.pads[d.index(pos{Q: c.Q, R: c.R})] != noPad {
				top, bottom = min(top, c.Center.Y), max(bottom, c.Center.Y)
			}
		}
		if top > 1.2 || bottom < o.Height-1.2 {
			t.Errorf("seed %d: the pads lie between %.1f and %.1f inches on a canvas of %g inches", seed, top, bottom, o.Height)
		}
	}
}

// TestCenterChip checks that the first chip lies at the center and is the largest one,
// and that a single chip has the same size and the same branches as without the option.
func TestCenterChip(t *testing.T) {
	branches := func(d *design) (sides [sidesPerChip]bool) {
		for side := range sidesPerChip {
			sides[side] = d.branch[d.index(d.chips[0].center.Add(times(latticepath.Direction(side), d.chips[0].size+1)))] != 0
		}
		return sides
	}
	for seed := range int64(60) {
		o := shortOptions(seed)
		if seed%2 == 0 {
			o.Reach = 0
		}
		if seed%5 == 0 {
			o.BottomWidth = 0.7 * o.Width
		}
		o.CenterChip = true
		d, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if d.chips[0].center != (pos{}) {
			t.Errorf("seed %d: the first chip lies at %v, want the center", seed, d.chips[0].center)
		}
		for _, c := range d.chips[1:] {
			if c.size > d.chips[0].size {
				t.Errorf("seed %d: a chip of size %d is larger than the one at the center, which has %d", seed, c.size, d.chips[0].size)
			}
		}

		o.Width, o.Height, o.BottomWidth, o.MaxChips, o.MaxChipSize, o.ConnectorCount = 8, 8, 0, 1, 6, 0
		o.Reach = 0.4
		centered, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		o.CenterChip = false
		other, err := buildBoard(t.Context(), o)
		if err != nil {
			t.Fatal(err)
		}
		if centered.chips[0].size != other.chips[0].size || branches(centered) != branches(other) {
			t.Errorf("seed %d: the option changes the size or the branches of the chip", seed)
		}
	}
}

func TestCellsStayInsideTheChip(t *testing.T) {
	for size := minChipSizeLimit; size <= maxChipSizeLimit; size++ {
		o := DefaultOptions()
		b := &board{o: o}
		cells := b.chipCells(chip{size: size}, stageRand(int64(size), stageGlow))
		if len(cells) < 7 {
			t.Errorf("a chip of size %d has %d cells, want at least 7", size, len(cells))
		}
		for _, c := range cells {
			// Both hexagons have the same orientation, so their sides are parallel.
			if side := sideDistance(c.at) + c.scale*math.Sqrt(3)/2; side > chipScale(size)*math.Sqrt(3)/2 {
				t.Errorf("size %d: the cell at %v crosses the outline", size, c.at)
			}
		}
	}
}

func TestScatteredHexagonsTouchNothing(t *testing.T) {
	o := shortOptions(3)
	o.Scatter = 1
	d, err := buildBoard(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	var specks []hexgrid.GridPosition
	for _, c := range d.layers[len(d.layers)-layerCount+scatterLayer].Components {
		specks = append(specks, c.Position)
		for i := range sidesPerChip {
			if p := c.Position.Add(latticepath.Direction(i)); d.contains(p) && d.flow[d.index(p)] > 0 {
				t.Errorf("the hexagon at %v touches a trace", c.Position)
			}
		}
	}
	if len(specks) < 5 {
		t.Errorf("the board has %d scattered hexagons, want more", len(specks))
	}
}
