package genopts

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/geometry"
)

func TestCanvasNormalizeFillsDefaults(t *testing.T) {
	got, err := Canvas{Width: 4, Height: 3, Background: "  "}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	want := Canvas{Width: 4, Height: 3, Orientation: "pointy", Background: "none"}
	if got != want {
		t.Errorf("Normalize() = %+v, want %+v", got, want)
	}
}

func TestCanvasNormalizeRejectsInvalidFields(t *testing.T) {
	valid := Canvas{Width: 4, Height: 3, Orientation: "flat", Background: "#000"}
	tests := []struct {
		name string
		edit func(*Canvas)
		want string
	}{
		{"orientation", func(c *Canvas) { c.Orientation = "sideways" }, "orientation must be"},
		{"zero width", func(c *Canvas) { c.Width = 0 }, "width must be finite"},
		{"infinite height", func(c *Canvas) { c.Height = math.Inf(1) }, "height must be finite"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c := valid
			test.edit(&c)
			if _, err := c.Normalize(); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("Normalize() error = %v, want an error containing %q", err, test.want)
			}
		})
	}
}

func TestPaletteNormalize(t *testing.T) {
	got, err := Palette{BaseColor: " #123 ", AccentColor: "red", BaseGlowBlurRadius: 0.1, BaseGlowOpacity: 0.5}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if got.BaseColor != "#123" {
		t.Errorf("BaseColor = %q, want the trimmed color #123", got.BaseColor)
	}

	tests := []struct {
		name    string
		palette Palette
		want    string
	}{
		{"empty base color", Palette{AccentColor: "red"}, "base color cannot be empty"},
		{"empty accent color", Palette{BaseColor: "red"}, "accent color cannot be empty"},
		{"enabled glow without blur", Palette{BaseColor: "red", AccentColor: "red", AccentGlow: true, AccentGlowOpacity: 1}, "enabled accent glow"},
		{"unknown base glow style", Palette{BaseColor: "red", AccentColor: "red", BaseGlowStyle: "fog"}, "base glow style must be"},
		{"unknown accent glow style", Palette{BaseColor: "red", AccentColor: "red", AccentGlowStyle: "fog"}, "accent glow style must be"},
		{"opacity above one", Palette{BaseColor: "red", AccentColor: "red", BaseGlowOpacity: 2}, "base glow opacity"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := test.palette.Normalize(); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("Normalize() error = %v, want an error containing %q", err, test.want)
			}
		})
	}
}

// TestSoftGlowStaysOutOfJSON checks that the default glow style does not
// appear in the metadata of an SVG, so that SVGs from before the option existed
// stay the same.
func TestSoftGlowStaysOutOfJSON(t *testing.T) {
	for style, recorded := range map[string]bool{"": false, "soft": false, "laser": true, "crisp": true} {
		p, err := Palette{BaseColor: "red", AccentColor: "red", BaseGlowStyle: style, AccentGlowStyle: style}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(encoded), "GlowStyle"); got != recorded {
			t.Errorf("style %q: JSON is %s, want GlowStyle recorded = %t", style, encoded, recorded)
		}
	}
}

func TestBackgroundGridNormalize(t *testing.T) {
	got, err := BackgroundGrid{GridColor: " #abc ", GridStrokeWidth: 0, GridScale: 1}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if got.GridColor != "#abc" {
		t.Errorf("GridColor = %q, want the trimmed color #abc", got.GridColor)
	}
	if _, err := (BackgroundGrid{GridStrokeWidth: -1, GridScale: 1}).Normalize(); err == nil {
		t.Error("Normalize accepted a negative grid stroke width")
	}
	for _, scale := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := (BackgroundGrid{GridScale: scale}).Normalize(); err == nil {
			t.Errorf("Normalize accepted a grid scale of %g", scale)
		}
	}
}

func validMosaic() BackgroundGrid {
	return BackgroundGrid{
		GridScale: 1, BackgroundTiles: BackgroundTilesMosaic,
		TileColor: DefaultTileColor, TileVariation: DefaultTileVariation, TileScale: DefaultTileScale,
	}
}

func TestBackgroundTilesNormalize(t *testing.T) {
	valid := validMosaic()
	valid.TileColor = " Teal "
	got, err := valid.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if got.TileColor != "Teal" {
		t.Errorf("TileColor = %q, want the trimmed color Teal", got.TileColor)
	}

	for name, change := range map[string]func(*BackgroundGrid){
		"unknown tiles":       func(g *BackgroundGrid) { g.BackgroundTiles = "bricks" },
		"no color":            func(g *BackgroundGrid) { g.TileColor = " " },
		"unknown color":       func(g *BackgroundGrid) { g.TileColor = "url(#x)" },
		"no variation":        func(g *BackgroundGrid) { g.TileVariation = 0 },
		"variation above one": func(g *BackgroundGrid) { g.TileVariation = 1.1 },
		"variation NaN":       func(g *BackgroundGrid) { g.TileVariation = math.NaN() },
		"no scale":            func(g *BackgroundGrid) { g.TileScale = 0 },
	} {
		g := validMosaic()
		change(&g)
		if _, err := g.Normalize(); err == nil {
			t.Errorf("%s: Normalize accepted %+v", name, g)
		}
	}
}

func TestRegionTilesNeedADesignWithRegions(t *testing.T) {
	for _, tiles := range []string{BackgroundTilesRegions, BackgroundTilesShield, BackgroundTilesHolo} {
		g := validMosaic()
		g.BackgroundTiles, g.TileOpacity, g.TileDamage = tiles, 0.4, 0.5
		if _, err := g.Normalize(); err == nil {
			t.Errorf("%s: Normalize accepted tiles that need regions", tiles)
		}
		got, err := g.NormalizeWithRegions()
		if err != nil {
			t.Fatalf("%s: %v", tiles, err)
		}
		if usesColor := got.TileColor != ""; usesColor != (tiles == BackgroundTilesRegions) {
			t.Errorf("%s: TileColor = %q", tiles, got.TileColor)
		}
		if usesOpacity := got.TileOpacity != 0; usesOpacity == (tiles == BackgroundTilesRegions) {
			t.Errorf("%s: TileOpacity = %g", tiles, got.TileOpacity)
		}
		if usesDamage := got.TileDamage != 0; usesDamage != (tiles == BackgroundTilesHolo) {
			t.Errorf("%s: TileDamage = %g", tiles, got.TileDamage)
		}
	}
	g := validMosaic()
	g.BackgroundTiles, g.TileOpacity, g.TileDamage = BackgroundTilesHolo, 0.4, 1.5
	if _, err := g.NormalizeWithRegions(); err == nil {
		t.Error("NormalizeWithRegions accepted a damage of 1.5")
	}
}

// TestNoTilesStayOutOfJSON checks that the tile options do not appear in the
// metadata of an SVG without tiles, so that SVGs from before the options
// existed stay the same.
func TestNoTilesStayOutOfJSON(t *testing.T) {
	for _, tiles := range []string{"", BackgroundTilesNone} {
		g := validMosaic()
		g.BackgroundTiles = tiles
		g, err := g.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(g)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(encoded), "Tile") {
			t.Errorf("tiles %q: JSON is %s, want no tile options", tiles, encoded)
		}
		if got := g.Tiles(0.2, nil); got != (geometry.Tiles{}) {
			t.Errorf("tiles %q: Tiles = %+v, want none", tiles, got)
		}
	}
}

// TestMosaicTilesTouchAtScaleOne checks the size of the tiles and that both
// halves of a seed select the shades.
func TestMosaicTilesTouchAtScaleOne(t *testing.T) {
	g := validMosaic()
	g.TileScale = 1
	low, high := int64(5), int64(5+1<<40)
	m := g.Tiles(0.3, &low)
	if width := m.Radius * math.Sqrt(3); math.Abs(width-0.3) > 1e-12 {
		t.Errorf("tiles are %g wide, want the pitch 0.3", width)
	}
	if other := g.Tiles(0.3, &high); other.Seed == m.Seed {
		t.Error("two seeds that differ in their upper halves give the same mosaic")
	}
}

func TestGridRadiusFillsTheCellAtScaleOne(t *testing.T) {
	const pitch = 0.3
	// Hexagons that share an edge have centers two apothems apart.
	radius := BackgroundGrid{GridScale: 1}.GridRadius(pitch)
	if apothem := radius * math.Sqrt(3) / 2; math.Abs(2*apothem-pitch) > 1e-12 {
		t.Errorf("two apothems at scale 1 = %g, want the pitch %g", 2*apothem, pitch)
	}
	if got := GridScaleForRadius(radius, pitch); math.Abs(got-1) > 1e-12 {
		t.Errorf("GridScaleForRadius(%g, %g) = %g, want 1", radius, pitch, got)
	}
}

func TestLatticeNormalize(t *testing.T) {
	valid := Lattice{
		Pitch:                       0.2,
		ComponentStrokeWidth:        0.01,
		ComponentMiddleHexagonScale: 0.6,
		ComponentInnerHexagonScale:  0.3,
		TraceStrokeWidth:            0.01,
		TraceSpacing:                0.02,
		NodeRadius:                  0.01,
	}
	got, err := valid.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if got.TerminalStyle != hexgrid.TerminalStyleHollow {
		t.Errorf("TerminalStyle = %q, want the default %q", got.TerminalStyle, hexgrid.TerminalStyleHollow)
	}
	tests := []struct {
		name string
		edit func(*Lattice)
		want string
	}{
		{"zero pitch", func(l *Lattice) { l.Pitch = 0 }, "pitch must be finite"},
		{"NaN trace spacing", func(l *Lattice) { l.TraceSpacing = math.NaN() }, "trace spacing must be finite"},
		{"inner scale above middle", func(l *Lattice) { l.ComponentInnerHexagonScale = 0.7 }, "0 < inner < middle < 1"},
		{"unknown terminal style", func(l *Lattice) { l.TerminalStyle = "square" }, "terminal style must be"},
		{"middle scale of one", func(l *Lattice) { l.ComponentMiddleHexagonScale = 1 }, "0 < inner < middle < 1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := valid
			test.edit(&l)
			if _, err := l.Normalize(); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Errorf("Normalize() error = %v, want an error containing %q", err, test.want)
			}
		})
	}
}

func TestPadChecks(t *testing.T) {
	tests := []struct {
		name, style        string
		width, radius      float64
		wantPads, wantWide string
	}{
		{"thin trace, small pad", "hollow", 0.02, 0.03, "", ""},
		{"thin trace, large pad", "hollow", 0.02, 0.09, "node radius plus trace stroke width must be less than a quarter of the pitch", "at most half the trace stroke width"},
		{"wide trace, hollow pad", "hollow", 0.16, 0.09, "but 0.09 + 0.16 is not less than 0.4 / 4", "at most half the trace stroke width"},
		{"wide trace, small pad", "hollow", 0.16, 0.08, "but 0.08 + 0.16 is not less than 0.4 / 4", ""},
		{"thin trace, large solid pad", "solid", 0.02, 0.09, "node radius plus trace stroke width", "node radius plus trace stroke width"},
		{"thin trace, no pads", "none", 0.02, 0.09, "", ""},
		{"wide trace, no pads", "none", 0.16, 0.09, "trace stroke width must be less than a quarter of the pitch, but 0.16", ""},
	}
	check := func(t *testing.T, name string, err error, want string) {
		t.Helper()
		if want == "" && err != nil {
			t.Errorf("%s() = %v, want nil", name, err)
		}
		if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%s() = %v, want an error containing %q", name, err, want)
		}
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			l := Lattice{Pitch: 0.4, TraceStrokeWidth: test.width, NodeRadius: test.radius, TerminalStyle: test.style}
			check(t, "CheckPads", l.CheckPads(), test.wantPads)
			check(t, "CheckHollowPads", l.CheckHollowPads(), test.wantWide)
		})
	}
}

// TestEmbeddedFieldsUseFlatJSONNames checks that a struct that embeds the
// shared types encodes their fields at the top level of its JSON object, which
// keeps the field names of the generators' stored metadata and web requests.
func TestEmbeddedFieldsUseFlatJSONNames(t *testing.T) {
	type options struct {
		Canvas
		Palette
		Lattice
		BackgroundGrid
		Extra int
	}
	encoded, err := json.Marshal(options{Canvas: Canvas{Width: 4}, Extra: 1})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Width", "BaseColor", "Pitch", "GridColor", "Extra"} {
		if _, found := fields[name]; !found {
			t.Errorf("JSON object %s has no top-level field %q", encoded, name)
		}
	}
	if _, found := fields["Canvas"]; found {
		t.Errorf("JSON object %s nests the Canvas fields", encoded)
	}
}

func TestCanvasOutline(t *testing.T) {
	c := Canvas{Width: 10, Height: 8, BottomWidth: 6}
	if _, err := c.Normalize(); err != nil {
		t.Fatal(err)
	}
	if got := c.Outline(); got.TopWidth != 0 || got.BottomWidth != 6 {
		t.Errorf("Outline() = %+v, want a bottom width of 6", got)
	}
	c.TopWidth = 11
	if _, err := c.Normalize(); err == nil || !strings.Contains(err.Error(), "outline top width") {
		t.Errorf("Normalize() error = %v, want an error about the outline top width", err)
	}
}

func TestCanvasLeavesZeroOutlineWidthsOutOfJSON(t *testing.T) {
	encoded, err := json.Marshal(Canvas{Width: 10, BottomWidth: 6})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(encoded), "TopWidth") || !strings.Contains(string(encoded), `"BottomWidth":6`) {
		t.Errorf("JSON = %s, want BottomWidth without TopWidth", encoded)
	}
}
