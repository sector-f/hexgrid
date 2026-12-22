package hexgrid

import (
	"strings"
	"testing"
)

func glowScene(style string) Scene {
	return Scene{Options: DefaultOptions(), Layers: []Layer{{
		Name: "base", GlowEnabled: true, GlowStyle: style,
		GlowBlurRadius: DefaultGlowBlurRadius, GlowOpacity: DefaultGlowOpacity,
		Components: []GridComponent{{Style: ComponentStyleDouble}},
	}}}
}

func TestRenderPassesTheGlowStyleOn(t *testing.T) {
	visual, err := BuildGeometry(glowScene(GlowStyleLaser))
	if err != nil {
		t.Fatal(err)
	}
	if got := visual.Layers[0].GlowStyle; got != GlowStyleLaser {
		t.Errorf("GlowStyle = %q, want %q", got, GlowStyleLaser)
	}
}

func TestRenderRejectsAnUnknownGlowStyle(t *testing.T) {
	if _, err := Render(glowScene("fog")); err == nil || !strings.Contains(err.Error(), "glow style must be") {
		t.Errorf("error = %v, want one about the glow style", err)
	}
}
