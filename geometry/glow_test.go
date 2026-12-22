package geometry

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

// glowTestScene has one layer with every kind of shape that a layer can draw.
func glowTestScene(style string) Scene {
	return Scene{
		Width: 4, Height: 3, Orientation: "pointy", Color: "#123456",
		ComponentStrokeWidth: 0.02, ComponentMiddleHexagonScale: 0.6, ComponentInnerHexagonScale: 0.3,
		TraceStrokeWidth: 0.04, NodeRadius: 0.05,
		Layers: []Layer{{
			Name: "base", Color: "#ff0000",
			GlowEnabled: true, GlowStyle: style, GlowBlurRadius: 0.1, GlowOpacity: 0.5,
			Components: []Component{
				{X: 1, Y: 1, Radius: 0.4, Style: ComponentStyleTriple},
				{X: 3, Y: 1, Radius: 0.4, Style: ComponentStyleFilled},
			},
			Traces:    []Trace{{Points: []Point{{X: 1, Y: 2}, {X: 3, Y: 2}}}},
			Terminals: []Terminal{{X: 3, Y: 2, Radius: 0.05}, {X: 1, Y: 2, Radius: 0.05, Solid: true}},
			Labels:    []Label{{Text: "R1", X: 2, Y: 1, Anchor: "middle"}},
		}},
	}
}

// groupIDs returns the IDs of the groups of an SVG in the order in which the
// SVG draws them. It fails the test if two elements have the same ID.
func groupIDs(t *testing.T, svg string) []string {
	t.Helper()
	var groups []string
	seen := map[string]bool{}
	decoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return groups
		}
		if err != nil {
			t.Fatal(err)
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		for _, attribute := range element.Attr {
			if attribute.Name.Local != "id" {
				continue
			}
			if seen[attribute.Value] {
				t.Errorf("two elements have the ID %q", attribute.Value)
			}
			seen[attribute.Value] = true
			if element.Name.Local == "g" {
				groups = append(groups, attribute.Value)
			}
		}
	}
}

func TestGlowStylesDrawTheirPartsInOrder(t *testing.T) {
	shapes := func(prefix string) []string {
		return []string{prefix + "traces", prefix + "components", prefix + "terminal-pads"}
	}
	join := func(lists ...[]string) string {
		var all []string
		for _, list := range lists {
			all = append(all, list...)
		}
		return strings.Join(all, " ")
	}
	labels := []string{"base-component-labels"}
	soft := "base-traces base-components base-component-labels base-terminal-pads"
	core := join([]string{"base-core"}, shapes("base-core-"), labels)
	tests := []struct {
		style  string
		groups string
		blurs  int
	}{
		{"", soft, 1},
		{GlowStyleSoft, soft, 1},
		{GlowStyleSaber, join([]string{"base-halo"}, shapes("base-halo-"), shapes("base-")) + " " + core, 1},
		{GlowStyleCrisp, join(shapes("base-")) + " " + core, 0},
	}
	for _, test := range tests {
		t.Run("style "+test.style, func(t *testing.T) {
			svg := Render(glowTestScene(test.style))
			if got := strings.Join(groupIDs(t, svg), " "); got != test.groups {
				t.Errorf("groups are\n%s\nwant\n%s", got, test.groups)
			}
			if got := strings.Count(svg, "<feGaussianBlur"); got != test.blurs {
				t.Errorf("the SVG has %d blurs, want %d", got, test.blurs)
			}
		})
	}
}

func TestSoftIsTheDefaultGlowStyle(t *testing.T) {
	if Render(glowTestScene("")) != Render(glowTestScene(GlowStyleSoft)) {
		t.Error("an empty glow style and the soft style draw different SVGs")
	}
}

func TestALayerWithoutGlowIgnoresTheGlowStyle(t *testing.T) {
	plain, styled := glowTestScene(""), glowTestScene(GlowStyleSaber)
	plain.Layers[0].GlowEnabled, styled.Layers[0].GlowEnabled = false, false
	if Render(plain) != Render(styled) {
		t.Error("the glow style changes a layer whose glow is off")
	}
}

// TestCoreIsHalfAsWide checks the sizes of the core of each kind of shape. A
// size that the renderer draws is a radius plus half the width of its outline.
func TestCoreIsHalfAsWide(t *testing.T) {
	scene := glowTestScene(GlowStyleCrisp)
	original := scene.Layers[0]
	thin, core := coreOf(scene, original)
	if thin.TraceStrokeWidth != 0.02 || thin.ComponentStrokeWidth != 0.01 {
		t.Errorf("core stroke widths = %g and %g, want half of 0.04 and 0.02", thin.TraceStrokeWidth, thin.ComponentStrokeWidth)
	}
	if got, want := core.Components[0].Radius, original.Components[0].Radius; got != want {
		t.Errorf("the core of an outline has the radius %g, want %g", got, want)
	}
	if got, want := core.Components[1].Radius, original.Components[1].Radius/2; got != want {
		t.Errorf("the core of a filled component has the radius %g, want %g", got, want)
	}
	if core.Terminals[0] != original.Terminals[0] {
		t.Errorf("the core of a hollow pad is %+v, want %+v", core.Terminals[0], original.Terminals[0])
	}
	if got, want := core.Terminals[1].Radius, original.Terminals[1].Radius/2; got != want {
		t.Errorf("the core of a solid pad has the radius %g, want %g", got, want)
	}
	if original.Components[1].Radius != 0.4 || original.Terminals[1].Radius != 0.05 {
		t.Error("coreOf changed the layer that it received")
	}
}

// TestAPadWithoutAHoleStaysADisc checks that the thinner line of the core does
// not open a hole in a pad that is too small to have one.
func TestAPadWithoutAHoleStaysADisc(t *testing.T) {
	scene := glowTestScene(GlowStyleCrisp)
	scene.Layers[0].Terminals = []Terminal{{X: 1, Y: 2, Radius: 0.015}}
	thin, core := coreOf(scene, scene.Layers[0])
	if !core.Terminals[0].isDisc(thin.TraceStrokeWidth) {
		t.Error("the core of a pad without a hole is a ring")
	}
}
