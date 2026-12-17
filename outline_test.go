package hexgrid

import (
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

// outlineScene returns a scene with one component and the given outline.
func outlineScene(outline geometry.Outline) Scene {
	options := DefaultOptions()
	options.Outline = outline
	return Scene{
		Options: options,
		Layers: []Layer{{
			Name:       "base",
			Components: []GridComponent{{Position: GridPosition{Q: 0, R: 0}, Style: ComponentStyleSingle}},
		}},
	}
}

func TestRenderClipsToTheOutline(t *testing.T) {
	svg, err := Render(outlineScene(geometry.Outline{BottomWidth: 6}))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(svg, "<clipPath") || !strings.Contains(svg, "clip-path=") {
		t.Error("the SVG of a scene with a narrower bottom has no clip path")
	}
}

func TestRenderRejectsAnOutlineWiderThanTheCanvas(t *testing.T) {
	_, err := Render(outlineScene(geometry.Outline{TopWidth: DefaultOptions().Width + 1}))
	if err == nil || !strings.Contains(err.Error(), "outline top width") {
		t.Errorf("Render() error = %v, want an error about the outline top width", err)
	}
}
