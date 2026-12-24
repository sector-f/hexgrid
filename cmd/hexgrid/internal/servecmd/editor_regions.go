package servecmd

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

const (
	maxEditorRegions = 1000
	// maxEditorRegionCells leaves room for the cells just outside the largest
	// canvas that the server accepts.
	maxEditorRegionCells = 2 * weblimit.MaxLatticeCells
)

// editorRegion is one region of the design that the editor imported. The user
// cannot edit the regions, but the background tiles can show them. Runs lists
// the cells of the region. Dimming is like that of editorComponent.
type editorRegion struct {
	Color   string            `json:"color"`
	Runs    []editorRegionRun `json:"runs"`
	Dimming float64           `json:"dimming,omitempty"`
}

// editorRegionRun is a row of cells with the same level. It holds the q and r
// positions of the first cell, the number of cells, and the level. The
// positions of the other cells follow in the direction (1, 0). A layout can have
// thousands of runs, so JSON stores each one as a short array.
type editorRegionRun [4]float64

// sceneRegions converts the regions of the request into regions of a scene.
func (r editorRequest) sceneRegions() ([]hexgrid.Region, error) {
	if len(r.Regions) > maxEditorRegions {
		return nil, fmt.Errorf("a layout can have at most %d regions", maxEditorRegions)
	}
	if !validDimming(1 - r.TileBrightness) {
		return nil, errors.New("the tile brightness must be between 0 and 1")
	}
	var regions []hexgrid.Region
	total := 0
	for i, region := range r.Regions {
		if !paintPattern.MatchString(region.Color) {
			return nil, fmt.Errorf("the color of region %d must be a hex color or a CSS color name", i)
		}
		if !validDimming(region.Dimming) {
			return nil, fmt.Errorf("the dimming of region %d must be between 0 and 1", i)
		}
		converted := hexgrid.Region{Color: region.Color, Dimming: dimBoth(region.Dimming, 1-r.TileBrightness)}
		for _, run := range region.Runs {
			for _, v := range run[:3] {
				if v != math.Trunc(v) || math.Abs(v) > maxEditorRegionCells {
					return nil, fmt.Errorf("region %d has an invalid run of cells", i)
				}
			}
			q, row, count := int(run[0]), int(run[1]), int(run[2])
			total += max(1, count)
			if count < 1 || total > maxEditorRegionCells {
				return nil, fmt.Errorf("region %d has an empty run, or the regions have more than %d cells", i, maxEditorRegionCells)
			}
			for k := range count {
				converted.Cells = append(converted.Cells, hexgrid.RegionCell{Position: hexgrid.GridPosition{Q: q + k, R: row}, Level: run[3]})
			}
		}
		regions = append(regions, converted)
	}
	return regions, nil
}

// editorRegions converts the regions of a scene into regions of a layout.
func editorRegions(regions []hexgrid.Region) []editorRegion {
	result := []editorRegion{}
	for _, region := range regions {
		cells := slices.Clone(region.Cells)
		slices.SortFunc(cells, func(a, b hexgrid.RegionCell) int {
			return cmp.Or(cmp.Compare(a.Position.R, b.Position.R), cmp.Compare(a.Position.Q, b.Position.Q))
		})
		converted := editorRegion{Color: region.Color, Runs: []editorRegionRun{}, Dimming: editorDimming(region.Dimming)}
		for _, c := range cells {
			q, r := float64(c.Position.Q), float64(c.Position.R)
			if n := len(converted.Runs); n > 0 {
				last := &converted.Runs[n-1]
				if last[1] == r && last[0]+last[2] == q && last[3] == c.Level {
					last[2]++
					continue
				}
			}
			converted.Runs = append(converted.Runs, editorRegionRun{q, r, 1, c.Level})
		}
		result = append(result, converted)
	}
	return result
}
