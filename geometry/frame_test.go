package geometry

import (
	"encoding/xml"
	"io"
	"math"
	"math/bits"
	"strings"
	"testing"
)

// TestPlacementKeepsTheDesignInsideTheFrame checks many canvas shapes, because
// the title block and the rulers depend on the shape.
func TestPlacementKeepsTheDesignInsideTheFrame(t *testing.T) {
	for _, style := range []string{FrameStyleSchematic, FrameStyleHUD} {
		for _, size := range [][2]float64{{10, 8}, {8, 10}, {18, 24}, {12, 12}, {60, 2}, {2, 60}, {0.5, 0.4}} {
			width, height := size[0], size[1]
			x, y, scale := Frame{Style: style}.Placement(width, height)
			if scale <= 0.5 || scale >= 1 {
				t.Errorf("%s on %gx%g: scale %g", style, width, height, scale)
			}
			if x <= 0 || y <= 0 || x+scale*width >= width || y+scale*height >= height {
				t.Errorf("%s on %gx%g: the design starts at (%g, %g) with scale %g", style, width, height, x, y, scale)
			}
			if right := width - x - scale*width; math.Abs(right-x) > 1e-9 {
				t.Errorf("%s on %gx%g: the design is off center: %g on the left and %g on the right", style, width, height, x, right)
			}
		}
	}
	if x, y, scale := (Frame{}).Placement(10, 8); x != 0 || y != 0 || scale != 1 {
		t.Errorf("without a frame, the design is at (%g, %g) with scale %g", x, y, scale)
	}
}

// TestCodeHoldsTheNumber reads the number back from the bits of the code.
func TestCodeHoldsTheNumber(t *testing.T) {
	cells, corners := codeCells()
	if len(cells) != 64+codeCheckBits || len(corners) != 6 {
		t.Fatalf("the code has %d cells and %d corners, want %d and 6", len(cells), len(corners), 64+codeCheckBits)
	}
	inverse := func(odd uint64) uint64 {
		x := odd
		for range 6 {
			x *= 2 - odd*x
		}
		return x
	}
	unshift := func(v uint64, shift int) uint64 {
		result := v
		for range 3 {
			result = v ^ result>>shift
		}
		return result
	}
	for _, number := range []uint64{0, 1, 7, 1 << 63, math.MaxUint64, 0x123456789abcdef} {
		var mixed uint64
		for i, bit := range codeBits(number)[:64] {
			if bit {
				mixed |= 1 << i
			}
		}
		v := unshift(mixed, 31) * inverse(0x94d049bb133111eb)
		v = unshift(v, 27) * inverse(0xbf58476d1ce4e5b9)
		if got := unshift(v, 30) - 0x9e3779b97f4a7c15; got != number {
			t.Errorf("the code of %#x holds %#x", number, got)
		}
		if n := bits.OnesCount64(mixed); n < 16 || n > 48 {
			t.Errorf("the code of %#x has %d ones among 64 bits", number, n)
		}
	}
}

func framedScene(style string) Scene {
	return Scene{
		Width: 10, Height: 8, Orientation: "pointy", Color: "#fff", Background: "#000",
		Grid:                 Grid{Pitch: 0.5, Radius: 0.25},
		ComponentStrokeWidth: 0.01, ComponentMiddleHexagonScale: 0.6, ComponentInnerHexagonScale: 0.3,
		TraceStrokeWidth: 0.01, NodeRadius: 0.1,
		Layers: []Layer{{Name: "base", Traces: []Trace{
			{Points: []Point{{1, 1}, {5, 1}}, HideTerminal: true},
			{Points: []Point{{1, 2}, {3, 2}}},
		}}},
		Frame: Frame{Style: style, Color: "#fff", AccentColor: "red", Fields: []FrameField{
			{Role: FrameRoleTitle, Name: "TITLE", Text: "A <B> & \"C\""},
			{Role: FrameRoleFact, Name: "HOSTS", Text: "12"},
			{Role: FrameRoleFact, Name: "HIDDEN FACT"},
			{Role: FrameRoleDetail, Name: "SHEET", Text: "10×8 IN"},
		}},
	}
}

func TestRenderDrawsTheFrame(t *testing.T) {
	for _, style := range []string{FrameStyleSchematic, FrameStyleHUD} {
		scene := framedScene(style)
		scene.Wear = Wear{Amount: 0.5, Seed: 3}
		svg := Render(scene)
		decoder := xml.NewDecoder(strings.NewReader(svg))
		var text strings.Builder
		for {
			token, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: the SVG is not well formed: %v", style, err)
			}
			if data, ok := token.(xml.CharData); ok {
				text.Write(data)
			}
		}
		for _, want := range []string{"A <B> & \"C\"", "HOSTS", "12", "10×8 IN"} {
			if !strings.Contains(text.String(), want) {
				t.Errorf("%s: the frame lacks %q", style, want)
			}
		}
		if strings.Contains(text.String(), "HIDDEN FACT") {
			t.Errorf("%s: the frame shows a field without text", style)
		}
		for _, want := range []string{`id="frame-design"`, `clip-path="url(#frame-design-clip)"`, `<clipPath id="frame-design-clip">`, `mask="url(#wear-mask)"`, `<mask id="wear-mask"`} {
			if !strings.Contains(svg, want) {
				t.Errorf("%s: the SVG lacks %s", style, want)
			}
		}
		// The wear must not make holes in the background.
		if strings.Index(svg, `id="background-fill"`) > strings.Index(svg, `mask="url(#wear-mask)"`) {
			t.Errorf("%s: the wear covers the background", style)
		}
	}
}

// TestTextFitsItsRoom checks that a long text shrinks instead of running into its
// neighbors.
func TestTextFitsItsRoom(t *testing.T) {
	scene := framedScene(FrameStyleHUD)
	scene.Frame.Fields[0].Text = strings.Repeat("W", 120)
	short, long := Render(framedScene(FrameStyleHUD)), Render(scene)
	size := func(svg string) string {
		_, rest, _ := strings.Cut(svg[strings.Index(svg, `<g id="frame"`):], `text-anchor="start"`)
		before := svg[:len(svg)-len(rest)]
		_, value, _ := strings.Cut(before[strings.LastIndex(before, "font-size="):], `"`)
		value, _, _ = strings.Cut(value, `"`)
		return value
	}
	if size(short) == size(long) {
		t.Errorf("a title of 120 characters has the same font size, %s, as a short one", size(long))
	}
}

func TestTraceLengthMeasuresTheDrawnLines(t *testing.T) {
	scene := framedScene("")
	// The second trace stops at the edge of its terminal pad.
	if got, want := TraceLength(scene), 4+2-0.1; math.Abs(got-want) > 1e-9 {
		t.Errorf("trace length = %g, want %g", got, want)
	}
	scene.Frame.Style = FrameStyleHUD
	_, _, scale := scene.Frame.Placement(scene.Width, scene.Height)
	if got, want := TraceLength(scene), 5.9*scale; math.Abs(got-want) > 1e-9 {
		t.Errorf("trace length inside a frame = %g, want %g", got, want)
	}
}

// TestWearOnlyAddsDamage checks that a larger amount keeps the chips of a smaller
// one.
func TestWearOnlyAddsDamage(t *testing.T) {
	chips := func(amount float64, seed uint32) []string {
		scene := framedScene("")
		scene.Wear = Wear{Amount: amount, Seed: seed}
		_, path, _ := strings.Cut(wearDefinitions(scene), `<path d="`)
		path, _, _ = strings.Cut(path, `"`)
		return strings.Split(strings.TrimSuffix(path, "Z"), "Z")
	}
	light, heavy := chips(0.2, 1), chips(0.7, 1)
	if len(light) < 50 || len(heavy) <= len(light) {
		t.Fatalf("%d chips at 0.2 and %d chips at 0.7", len(light), len(heavy))
	}
	all := make(map[string]bool)
	for _, chip := range heavy {
		all[chip] = true
	}
	for _, chip := range light {
		if !all[chip] {
			t.Fatal("a chip at 0.2 is missing at 0.7")
		}
	}
	if other := chips(0.2, 2); other[0] == light[0] {
		t.Error("two seeds give the same wear")
	}
	if wearDefinitions(framedScene("")) != "" {
		t.Error("a scene without wear has a mask")
	}
	for _, amount := range []float64{-0.1, 1.1, math.NaN()} {
		if (Wear{Amount: amount}).Validate() == nil {
			t.Errorf("a wear of %g is valid", amount)
		}
	}
}
