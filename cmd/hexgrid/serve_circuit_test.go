package main

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/sector-f/hexgrid/generators/circuit"
)

func validCircuitRequest() circuitRequest {
	o := circuit.DefaultOptions()
	return circuitRequest{
		Width: o.Width, Height: o.Height, Color: o.Color, Background: o.Background,
		Orientation: o.Orientation, ComponentCount: o.ComponentCount,
		ComponentRadius: o.ComponentRadius, RoutingPitch: o.RoutingPitch,
		AutoRoutingPitch: o.AutoRoutingPitch, GridRadius: o.GridRadius,
		GridGap: o.GridGap, GridWidth: o.GridWidth,
		OmitPartialGridHexagons: o.OmitPartialGridHexagons,
		Connections:             o.Connections, MaxParallel: o.MaxParallel,
		TrackCountWeights: "11.1111,44.44445,44.44445",
		ParallelSpacing:   o.ParallelSpacing, StrokeWidth: o.StrokeWidth,
		TraceWidth: o.TraceWidth, NodeRadius: o.NodeRadius,
		TraceClearance: o.TraceClearance, DetailProb: o.DetailProb,
		ShowLabels: o.ShowLabels, LabelFont: o.LabelFont,
		LabelFontSize: o.LabelFontSize, LabelProbability: o.LabelProbability,
		FontColor:     o.FontColor,
		LabelDistance: o.LabelDistance, LabelInsideComponents: o.LabelInsideComponents,
		MaxRouteSteps: o.MaxRouteSteps,
		RouteAttempts: o.RouteAttempts, GenerationAttempts: o.GenerationAttempts, Seed: "42", SeedSet: true,
	}
}

func TestCircuitRequestMapsGenerationAttempts(t *testing.T) {
	req := validCircuitRequest()
	req.GenerationAttempts = 6
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GenerationAttempts != 6 {
		t.Fatalf("generation attempts = %d, want 6", got.GenerationAttempts)
	}
}

func TestCircuitRequestDefaultsGenerationAttemptsWhenOmitted(t *testing.T) {
	req := decodeWithout(t, validCircuitRequest(), defaultCircuitRequest(), "generationAttempts")
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GenerationAttempts != circuit.DefaultOptions().GenerationAttempts {
		t.Fatalf("generation attempts = %d, want %d", got.GenerationAttempts, circuit.DefaultOptions().GenerationAttempts)
	}
}

func TestCircuitRequestRejectsInvalidGenerationAttempts(t *testing.T) {
	for _, attempts := range []int{-1, 21} {
		req := validCircuitRequest()
		req.GenerationAttempts = attempts
		if _, err := req.options(); err == nil {
			t.Errorf("generation attempts %d should be rejected", attempts)
		}
	}
}

func TestCircuitRequestMapsGridColor(t *testing.T) {
	req := validCircuitRequest()
	req.Color = "#123456"
	req.GridColor = "#abcdef"

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Color != req.Color || got.GridColor != req.GridColor {
		t.Fatalf("colors = (%q, %q), want (%q, %q)", got.Color, got.GridColor, req.Color, req.GridColor)
	}
}

func TestCircuitRequestAllowsUnspecifiedGridColor(t *testing.T) {
	req := validCircuitRequest()
	req.GridColor = ""

	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.GridColor != "" {
		t.Fatalf("unspecified grid color = %q, want empty fallback value", got.GridColor)
	}
}

func TestCircuitRequestRejectsInvalidGridColor(t *testing.T) {
	req := validCircuitRequest()
	req.GridColor = "not a color"

	if _, err := req.options(); err == nil {
		t.Fatal("expected invalid grid color to be rejected")
	}
}

func TestCircuitRequestMapsFontColorOnlyWhenSpecified(t *testing.T) {
	for _, specified := range []bool{false, true} {
		req := validCircuitRequest()
		req.FontColor = "#123456"
		req.FontColorSpecified = specified

		got, err := req.options()
		if err != nil {
			t.Fatal(err)
		}
		want := ""
		if specified {
			want = "#123456"
		}
		if got.FontColor != want {
			t.Errorf("specified = %t: font color = %q, want %q", specified, got.FontColor, want)
		}
	}
}

func TestCircuitRequestMapsSeed(t *testing.T) {
	req := validCircuitRequest()
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Seed == nil || *got.Seed != 42 {
		t.Errorf("seed = %v, want a pointer to 42", got.Seed)
	}

	req.SeedSet = false
	got, err = req.options()
	if err != nil {
		t.Fatal(err)
	}
	if got.Seed != nil {
		t.Errorf("seed = %d, want nil when the seed is not fixed", *got.Seed)
	}
}

func TestEmptyCircuitRequestDescribesDefaultOptions(t *testing.T) {
	req := defaultCircuitRequest()
	if err := decodeRequest(bytes.NewBufferString(`{}`), &req); err != nil {
		t.Fatal(err)
	}
	got, err := req.options()
	if err != nil {
		t.Fatal(err)
	}
	if want := circuit.DefaultOptions(); !reflect.DeepEqual(got, want) {
		t.Errorf("options = %+v, want %+v", got, want)
	}
}

func TestCircuitRequestRejectsValuesAboveResourceLimits(t *testing.T) {
	tests := []struct {
		name string
		edit func(*circuitRequest)
	}{
		{"width", func(r *circuitRequest) { r.Width = 101 }},
		{"height", func(r *circuitRequest) { r.Height = 101 }},
		{"component count", func(r *circuitRequest) { r.ComponentCount = 501 }},
		{"connections", func(r *circuitRequest) { r.Connections = 1001 }},
		{"max parallel", func(r *circuitRequest) { r.MaxParallel = 13 }},
		{"max route steps", func(r *circuitRequest) { r.MaxRouteSteps = 1001 }},
		{"route attempts", func(r *circuitRequest) { r.RouteAttempts = 1001 }},
		{"generation attempts", func(r *circuitRequest) { r.GenerationAttempts = 21 }},
	}
	for _, tt := range tests {
		req := validCircuitRequest()
		tt.edit(&req)
		if _, err := req.options(); err == nil {
			t.Errorf("%s: expected the request to be rejected", tt.name)
		}
	}
}
