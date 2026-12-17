package gridgeom

import (
	"fmt"
	"math"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

func TestPositionToPoint(t *testing.T) {
	const (
		width, height = 10.0, 8.0
		pitch         = 0.5
		centerX       = width / 2
		centerY       = height / 2
	)
	// rowOffset is the distance between neighboring rows (pointy) or columns
	// (flat) of the lattice.
	rowOffset := pitch * math.Sqrt(3) / 2

	tests := []struct {
		orientation  string
		q, r         int
		wantX, wantY float64
	}{
		// In the pointy layout, +Q points east and +R points southeast.
		{"pointy", 0, 0, centerX, centerY},
		{"pointy", 1, 0, centerX + pitch, centerY},
		{"pointy", 0, 1, centerX + pitch/2, centerY + rowOffset},
		{"pointy", -1, 1, centerX - pitch/2, centerY + rowOffset},
		{"pointy", 3, -2, centerX + 2*pitch, centerY - 2*rowOffset},
		// In the flat layout, +Q points 30 degrees below east and +R points south.
		{"flat", 0, 0, centerX, centerY},
		{"flat", 1, 0, centerX + rowOffset, centerY + pitch/2},
		{"flat", 0, 1, centerX, centerY + pitch},
		{"flat", 1, -1, centerX + rowOffset, centerY - pitch/2},
		{"flat", -2, 3, centerX - 2*rowOffset, centerY + 2*pitch},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s (%d,%d)", tt.orientation, tt.q, tt.r), func(t *testing.T) {
			got := PositionToPoint(tt.q, tt.r, width, height, pitch, tt.orientation)
			if math.Abs(got.X-tt.wantX) > 1e-9 || math.Abs(got.Y-tt.wantY) > 1e-9 {
				t.Errorf("PositionToPoint() = (%v, %v), want (%v, %v)", got.X, got.Y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestCellsRespectMarginAndAreUnique(t *testing.T) {
	const width, height, pitch = 10.0, 8.0, 0.5

	for _, orientation := range []string{"pointy", "flat"} {
		for _, margin := range []float64{0, 0.3, 1, -0.3} {
			t.Run(fmt.Sprintf("%s margin %v", orientation, margin), func(t *testing.T) {
				cells := Cells(width, height, pitch, orientation, margin, geometry.Outline{})
				seen := make(map[[2]int]bool, len(cells))
				for _, cell := range cells {
					position := [2]int{cell.Q, cell.R}
					if seen[position] {
						t.Errorf("position %v appears more than once", position)
					}
					seen[position] = true

					if want := PositionToPoint(cell.Q, cell.R, width, height, pitch, orientation); cell.Center != want {
						t.Errorf("position %v has center %v, want %v", position, cell.Center, want)
					}
					x, y := cell.Center.X, cell.Center.Y
					if x < margin || x > width-margin || y < margin || y > height-margin {
						t.Errorf("position %v has center %v outside the margin", position, cell.Center)
					}
				}

				// Every lattice position whose center is within the margin must be
				// returned. This range is much wider than the canvas.
				for q := -60; q <= 60; q++ {
					for r := -60; r <= 60; r++ {
						point := PositionToPoint(q, r, width, height, pitch, orientation)
						inside := point.X >= margin && point.X <= width-margin &&
							point.Y >= margin && point.Y <= height-margin
						if inside && !seen[[2]int{q, r}] {
							t.Errorf("position (%d, %d) is within the margin but is missing", q, r)
						}
					}
				}
			})
		}
	}
}

func TestCellsRejectsInvalidInput(t *testing.T) {
	for _, pitch := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if cells := Cells(10, 8, pitch, "pointy", 0, geometry.Outline{}); len(cells) != 0 {
			t.Errorf("Cells() with pitch %v returned %d cells, want none", pitch, len(cells))
		}
	}
}

func TestSearchSize(t *testing.T) {
	limit, candidates := SearchSize(10, 8, 0.5)
	if limit != 39 || candidates != 79*79 {
		t.Errorf("SearchSize(10, 8, 0.5) = (%g, %g), want (39, %d)", limit, candidates, 79*79)
	}
}

func TestCellsDropsCellsOutsideTheOutline(t *testing.T) {
	const (
		width, height = 10.0, 8.0
		pitch, margin = 0.5, 0.25
	)
	outline := geometry.Outline{BottomWidth: 4}
	full := Cells(width, height, pitch, "pointy", margin, geometry.Outline{})
	narrow := Cells(width, height, pitch, "pointy", margin, outline)
	if len(narrow) == 0 || len(narrow) >= len(full) {
		t.Fatalf("the trapezoid keeps %d of %d cells, want some but not all", len(narrow), len(full))
	}

	kept := map[[2]int]bool{}
	for _, cell := range narrow {
		kept[[2]int{cell.Q, cell.R}] = true
		if !outline.Contains(cell.Center, width, height, margin) {
			t.Errorf("cell (%d, %d) at %v lies outside the outline", cell.Q, cell.R, cell.Center)
		}
	}
	dropped := 0
	for _, cell := range full {
		if kept[[2]int{cell.Q, cell.R}] {
			continue
		}
		dropped++
		if outline.Contains(cell.Center, width, height, margin) {
			t.Errorf("cell (%d, %d) at %v lies inside the outline, but Cells dropped it", cell.Q, cell.R, cell.Center)
		}
	}
	if dropped+len(narrow) != len(full) {
		t.Errorf("the trapezoid keeps %d cells and drops %d, which do not add up to the %d cells of the canvas", len(narrow), dropped, len(full))
	}

	// The bottom corners of the canvas lie outside the trapezoid, and its top
	// corners lie inside it.
	cornerCell := func(x, y float64) bool {
		for _, cell := range narrow {
			if math.Abs(cell.Center.X-x) < pitch && math.Abs(cell.Center.Y-y) < pitch {
				return true
			}
		}
		return false
	}
	if cornerCell(margin, height-margin) || cornerCell(width-margin, height-margin) {
		t.Error("the trapezoid keeps a cell at a bottom corner of the canvas")
	}
	if !cornerCell(margin, margin) || !cornerCell(width-margin, margin) {
		t.Error("the trapezoid drops the cells at the top corners of the canvas")
	}
}
