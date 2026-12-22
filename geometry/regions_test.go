package geometry

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// regionTestScene returns a scene whose left half is a cyan region and whose
// right half is a red one, with a strip of cells in no region between them.
func regionTestScene(style string) Scene {
	scene := Scene{
		Width: 6, Height: 4, Orientation: "pointy", Color: "#ffffff",
		Grid:    Grid{Pitch: 0.4, Radius: 0.2},
		Tiles:   Tiles{Style: style, Color: "#202020", Variation: 0.3, Radius: 0.2, Opacity: 0.6, Seed: 1},
		Regions: []Region{{Color: "#00ffff"}, {Color: "red"}},
	}
	for _, c := range gridCells(scene.Width, scene.Height, 0.4, scene.Orientation, -0.4) {
		switch x := c.center.X - scene.Width/2; {
		case x < -0.3:
			scene.Regions[0].Cells = append(scene.Regions[0].Cells, RegionCell{Q: c.q, R: c.r, Level: 0.5})
		case x > 0.3:
			scene.Regions[1].Cells = append(scene.Regions[1].Cells, RegionCell{Q: c.q, R: c.r, Level: 1})
		}
	}
	return scene
}

func TestRegionTilesLeanTowardTheColorOfTheRegion(t *testing.T) {
	scene := regionTestScene(TileStyleRegions)
	red, cyan, gray := 0, 0, 0
	for tile, fill := range tileColors(Render(scene)) {
		var x, y, r, g, b int
		fmt.Sscanf(tile, "M%d %d", &x, &y)
		fmt.Sscanf(fill, "#%02x%02x%02x", &r, &g, &b)
		left := x < userUnits(scene.Width/2)
		switch {
		case r > g && !left:
			red++
		case g > r && left:
			cyan++
		case r == g:
			gray++
		default:
			t.Errorf("the tile at %d, %d has the color %s of the other side", x, y, fill)
		}
	}
	if red == 0 || cyan == 0 || gray == 0 {
		t.Errorf("there are %d red, %d cyan, and %d gray tiles, want some of each", red, cyan, gray)
	}
}

func TestRegionLightLeavesCellsWithoutARegionEmpty(t *testing.T) {
	for _, style := range []string{TileStyleShield, TileStyleHolo} {
		scene := regionTestScene(style)
		svg := Render(scene)
		if got := strings.Contains(svg, "background-scan-lines"); got != (style == TileStyleHolo) {
			t.Errorf("%s: scan lines drawn = %t", style, got)
		}
		if !strings.Contains(svg, `<filter id="region-glow"`) || !strings.Contains(svg, `filter="url(#region-glow)"`) {
			t.Errorf("%s: the borders do not glow", style)
		}
		scene.Regions = nil
		if svg := Render(scene); strings.Contains(svg, "<path") {
			t.Errorf("%s: a scene without regions draws tiles", style)
		}
	}
}

var segmentPattern = regexp.MustCompile(`M(-?\d+) (-?\d+)L(-?\d+) (-?\d+)`)

// scanSegments returns the scan lines of an SVG as x1, y1, x2, y2.
func scanSegments(t *testing.T, svg string) [][4]float64 {
	t.Helper()
	group := regexp.MustCompile(`(?s)<g id="background-scan-lines".*?</g>`).FindString(svg)
	var result [][4]float64
	for _, match := range segmentPattern.FindAllStringSubmatch(group, -1) {
		var s [4]float64
		for i := range s {
			s[i], _ = strconv.ParseFloat(match[i+1], 64)
		}
		result = append(result, s)
	}
	if len(result) == 0 {
		t.Fatal("there are no scan lines")
	}
	return result
}

// TestScanLinesHaveNoGaps checks that each scan line of a region that covers the
// canvas crosses the canvas in one piece.
func TestScanLinesHaveNoGaps(t *testing.T) {
	for _, orientation := range []string{"pointy", "flat"} {
		scene := regionTestScene(TileStyleHolo)
		scene.Orientation = orientation
		scene.Regions = scene.Regions[:1]
		scene.Regions[0].Cells = nil
		for _, c := range gridCells(scene.Width, scene.Height, 0.4, orientation, -0.4) {
			scene.Regions[0].Cells = append(scene.Regions[0].Cells, RegionCell{Q: c.q, R: c.r, Level: 0.5})
		}
		angle := OrientationBaseAngle(orientation)
		length := map[int]float64{}
		for _, s := range scanSegments(t, Render(scene)) {
			// The outermost cells form a jagged edge outside the canvas, which can
			// split a line there.
			if max(s[0], s[2]) <= 0 || min(s[0], s[2]) >= 6000 || max(s[1], s[3]) <= 0 || min(s[1], s[3]) >= 4000 {
				continue
			}
			across := func(x, y float64) float64 { return y*math.Cos(angle) - x*math.Sin(angle) }
			if math.Abs(across(s[0], s[1])-across(s[2], s[3])) > 2 {
				t.Fatalf("%s: the scan line %v does not follow the grid", orientation, s)
			}
			length[int(math.Round(across(s[0], s[1])/20))]++
		}
		for line, parts := range length {
			if parts != 1 {
				t.Errorf("%s: the scan line at %d has %g parts, want 1", orientation, line*20, parts)
			}
		}
		// Three lines per pitch cross the canvas.
		if want := 25; len(length) < want {
			t.Errorf("%s: there are %d scan lines, want at least %d", orientation, len(length), want)
		}
	}
}

func TestTouchingRegionsHaveDifferentScanLines(t *testing.T) {
	scene := regionTestScene(TileStyleHolo)
	for i := range scene.Regions {
		scene.Regions[i].Cells = nil
	}
	for _, c := range gridCells(scene.Width, scene.Height, 0.4, scene.Orientation, -0.4) {
		side := 0
		if c.center.X > scene.Width/2 {
			side = 1
		}
		scene.Regions[side].Cells = append(scene.Regions[side].Cells, RegionCell{Q: c.q, R: c.r, Level: 0.5})
	}
	m := newRegionMap(scene, 0.4/math.Sqrt(3))
	if d := m.directions(2); d[0] == d[1] {
		t.Errorf("both regions have the direction %d", d[0])
	}
}

func TestDamageGrowsWithTheSetting(t *testing.T) {
	const size = 60
	count := func(damage float64) (broken int, kinds map[int]int) {
		tiles := Tiles{Style: TileStyleHolo, Damage: damage, Seed: 3}
		kinds = map[int]int{}
		for q := range size {
			for r := range size {
				state := tiles.damageOf(q, r, 1)
				kinds[int(state)]++
				if state != damageNone {
					broken++
				}
			}
		}
		return broken, kinds
	}
	none, _ := count(0)
	some, _ := count(0.3)
	all, kinds := count(1)
	if none != 0 || some < size*size/50 || some >= all || all > size*size*3/4 {
		t.Errorf("%d, %d, and %d of %d cells are broken at 0, 0.3, and 1", none, some, all, size*size)
	}
	if kinds[int(damageDark)] == 0 || kinds[int(damageFaint)] == 0 || kinds[int(damageHot)] == 0 {
		t.Errorf("the cells have the states %v, want all kinds of damage", kinds)
	}
}

// TestDamageAffectsOnlyHoloTiles checks that the other styles ignore Damage.
func TestDamageAffectsOnlyHoloTiles(t *testing.T) {
	for _, style := range []string{TileStyleMosaic, TileStyleRegions, TileStyleShield, TileStyleHolo} {
		scene := regionTestScene(style)
		whole := Render(scene)
		scene.Tiles.Damage = 0.8
		if changed := Render(scene) != whole; changed != (style == TileStyleHolo) {
			t.Errorf("%s: damage changes the drawing = %t", style, changed)
		}
	}
}

func TestTilesValidateDamage(t *testing.T) {
	for _, damage := range []float64{-0.1, 1.1, math.NaN()} {
		if err := (Tiles{Style: TileStyleHolo, Opacity: 1, Damage: damage}).Validate(); err == nil {
			t.Errorf("a damage of %g is valid, want an error", damage)
		}
	}
	for _, tiles := range []Tiles{{Style: TileStyleHolo, Opacity: 1, Damage: 1}, {Style: TileStyleShield, Opacity: 0.1}} {
		if err := tiles.Validate(); err != nil {
			t.Errorf("%+v is invalid: %v", tiles, err)
		}
	}
	if err := (Tiles{Style: "bricks"}).Validate(); err == nil {
		t.Error("an unknown style is valid, want an error")
	}
}

func TestTilesValidateOpacity(t *testing.T) {
	for _, style := range []string{TileStyleShield, TileStyleHolo} {
		for _, opacity := range []float64{0, -1, 1.1, math.NaN()} {
			if err := (Tiles{Style: style, Opacity: opacity}).Validate(); err == nil {
				t.Errorf("%s: an opacity of %g is valid, want an error", style, opacity)
			}
		}
	}
}

// TestRegionLinesStayThinNextToTheDesign checks that the scan lines of a coarse
// grid are limited by the lines of the design, and those of a fine grid are not.
func TestRegionLinesStayThinNextToTheDesign(t *testing.T) {
	for stroke, want := range map[float64]string{0.004: "8", 0.1: "18"} {
		scene := regionTestScene(TileStyleHolo)
		scene.TraceStrokeWidth, scene.ComponentStrokeWidth = stroke, 2*stroke
		if svg := Render(scene); !strings.Contains(svg, `<g id="background-scan-lines" fill="none" stroke-width="`+want+`"`) {
			t.Errorf("with traces %g wide, the scan lines are not %s units wide", stroke, want)
		}
	}
}
