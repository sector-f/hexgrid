package regionmap

import (
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

func newMap() *Map { return New(4, 3, 0.25, "pointy", geometry.Outline{}) }

func TestSpreadStopsAtItsLimitAndAtClosedCells(t *testing.T) {
	m := newMap()
	start := hexgrid.GridPosition{}
	m.Area[start] = 7
	wall := func(p hexgrid.GridPosition) bool { return p.Q == 1 }
	distance := m.Spread(2, wall)
	for _, p := range m.Cells {
		area, ok := m.Area[p]
		// The wall keeps the area on one side of it.
		want := p.Q < 1 && p.DistanceTo(start) <= 2
		if ok != want || ok && (area != 7 || distance[p] != p.DistanceTo(start)) {
			t.Errorf("%+v has area %d (%t) at distance %d, want it in the area: %t", p, area, ok, distance[p], want)
		}
	}
}

func TestSpreadGivesEachCellToTheNearestArea(t *testing.T) {
	m := newMap()
	a, b := hexgrid.GridPosition{Q: -3}, hexgrid.GridPosition{Q: 4}
	m.Area[a], m.Area[b] = 0, 1
	m.Spread(-1, nil)
	for _, p := range m.Cells {
		area, ok := m.Area[p]
		if !ok {
			t.Fatalf("%+v belongs to no area", p)
		}
		if da, db := p.DistanceTo(a), p.DistanceTo(b); da < db && area != 0 || db < da && area != 1 {
			t.Errorf("%+v belongs to area %d, but its distances are %d and %d", p, area, da, db)
		}
	}
}

func TestFillSeparatesCellsAtClosedCells(t *testing.T) {
	m := newMap()
	m.Area[hexgrid.GridPosition{Q: -2}] = 0
	groups := m.Fill(1, func(p hexgrid.GridPosition) bool { return p.Q == 1 })
	if len(groups) != 2 {
		t.Fatalf("Fill made %d areas, want 2", len(groups))
	}
	for _, p := range m.Cells {
		area, ok := m.Area[p]
		switch {
		case p.Q == 1:
			if ok {
				t.Errorf("the closed cell %+v belongs to area %d", p, area)
			}
		case p == hexgrid.GridPosition{Q: -2}:
			if area != 0 {
				t.Errorf("Fill changed the area of %+v to %d", p, area)
			}
		case !ok || area != m.Area[hexgrid.GridPosition{Q: 0}] && p.Q < 1 || area != m.Area[hexgrid.GridPosition{Q: 2}] && p.Q > 1:
			t.Errorf("%+v belongs to area %d (%t)", p, area, ok)
		}
	}
}

func TestLevelsAndRegions(t *testing.T) {
	m := newMap()
	m.Area[hexgrid.GridPosition{Q: -3}], m.Area[hexgrid.GridPosition{Q: 4}] = 0, 1
	m.Spread(-1, nil)
	levels := m.Levels(2, []float64{0.2, 0.8})
	if levels[0] == levels[1] {
		t.Errorf("two areas that touch have the same level %g", levels[0])
	}
	regions := m.Regions([]string{"red", "blue"}, func(_ hexgrid.GridPosition, area int) float64 { return levels[area] })
	if len(regions) != 2 || regions[0].Color != "red" || regions[1].Color != "blue" {
		t.Fatalf("regions = %+v, want a red one and a blue one", regions)
	}
	if got := len(regions[0].Cells) + len(regions[1].Cells); got != len(m.Cells) {
		t.Errorf("the regions have %d cells, want all %d", got, len(m.Cells))
	}
	for i, region := range regions {
		for _, c := range region.Cells {
			if m.Area[c.Position] != i || c.Level != levels[i] {
				t.Fatalf("region %d has the cell %+v of area %d", i, c, m.Area[c.Position])
			}
		}
	}
}
