package hexgrid

import (
	"strings"
	"testing"
)

// TestFilledDestinationLooksTheSameWithOrWithoutTerminal checks that a trace that
// ends at a filled component renders the same SVG whether or not it hides its
// terminal. The cases cover a filled component that the trace's own layer draws
// and one that only a lower layer draws, which the trace would otherwise cover.
func TestFilledDestinationLooksTheSameWithOrWithoutTerminal(t *testing.T) {
	source, end := GridPosition{Q: -2}, GridPosition{Q: 2}
	filled := []GridComponent{
		{Position: source, Style: ComponentStyleSingle},
		{Position: end, Style: ComponentStyleFilled},
	}
	hidden := []GridComponent{
		{Position: source, Style: ComponentStyleSingle, Hidden: true},
		{Position: end, Style: ComponentStyleSingle, Hidden: true},
	}
	tests := []struct {
		name  string
		scene func(hideTerminal bool) Scene
	}{
		{"same layer", func(hideTerminal bool) Scene {
			return Scene{
				Options: DefaultOptions(),
				Layers: []Layer{{
					Name:           "base",
					GlowEnabled:    true,
					GlowBlurRadius: DefaultGlowBlurRadius,
					GlowOpacity:    DefaultGlowOpacity,
					Components:     filled,
					Traces:         []GridTrace{{Start: source, Path: path(end), Lines: 2, HideTerminal: hideTerminal}},
				}},
			}
		}},
		{"lower layer", func(hideTerminal bool) Scene {
			return Scene{
				Options: DefaultOptions(),
				Layers: []Layer{{
					Name:       "base",
					Components: filled,
				}, {
					Name:       "power",
					Color:      "#ff0000",
					Components: hidden,
					Traces:     []GridTrace{{Start: source, Path: path(end), Lines: 2, HideTerminal: hideTerminal}},
				}},
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withPads, err := Render(tt.scene(false))
			if err != nil {
				t.Fatal(err)
			}
			withoutPads, err := Render(tt.scene(true))
			if err != nil {
				t.Fatal(err)
			}
			if withPads != withoutPads {
				t.Errorf("the SVG differs with HideTerminal:\nfalse: %s\ntrue:  %s", withPads, withoutPads)
			}
			if strings.Contains(withPads, "<circle") {
				t.Errorf("the SVG draws a terminal pad: %s", withPads)
			}
		})
	}
}

// TestRenderNeverPlacesLabelInsideFilledComponent checks that a label request
// whose external candidates all fail does not fall back to the inside of a
// filled component, although it does fall back to the inside of an outlined
// one. The component nearly fills the canvas, so no label fits beside it.
func TestRenderNeverPlacesLabelInsideFilledComponent(t *testing.T) {
	for _, style := range []ComponentStyle{ComponentStyleSingle, ComponentStyleFilled} {
		o := DefaultOptions()
		// The component's radius is 0.48 inch, so it is 0.96 inch tall and
		// about 0.83 inch wide.
		o.Width, o.Height = 0.86, 0.98
		scene := Scene{
			Options: o,
			Layers: []Layer{{
				Name:       "base",
				Components: []GridComponent{{Style: style, RadiusScale: 1.2}},
				Labels: []GridLabelRequest{{
					Candidates:     []GridLabelCandidate{{Text: "WWWW"}},
					InsideFallback: true,
					Gap:            0.02,
					ObjectGap:      0.02,
				}},
			}},
		}
		visual, err := BuildGeometry(scene)
		if err != nil {
			t.Fatal(err)
		}
		wantLabels := 1
		if style == ComponentStyleFilled {
			wantLabels = 0
		}
		if got := len(visual.Layers[0].Labels); got != wantLabels {
			t.Errorf("style %d: %d labels, want %d", style, got, wantLabels)
		}
		if got := len(visual.Layers[0].Labels); got == 1 && !visual.Layers[0].Labels[0].Inside {
			t.Errorf("style %d: the label was placed outside the component", style)
		}
	}
}
