package view_test

import (
	"context"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/sector-f/hexgrid/view"
)

func vaultScene(t *testing.T) hexgrid.Scene {
	t.Helper()
	// JSON readers that use floating-point numbers round a seed of this size.
	seed := int64(1<<62 + 1)
	o := vault.DefaultOptions()
	o.Seed = &seed
	scene, err := vault.GenerateScene(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	return scene
}

func TestFlatViewMatchesHexgrid(t *testing.T) {
	scene := vaultScene(t)
	want, err := hexgrid.Render(scene)
	if err != nil {
		t.Fatal(err)
	}
	// The flat view ignores the other options, even invalid ones.
	o := view.DefaultOptions(view.Flat)
	o.Zoom = -1
	if got, err := view.Render(scene, o); err != nil || got != want {
		t.Errorf("the flat view differs from hexgrid.Render (error %v)", err)
	}
	if got, err := view.Render(scene, view.Options{}); err != nil || got != want {
		t.Errorf("the empty view differs from the flat view (error %v)", err)
	}
}

func TestMetadataRecordsTheView(t *testing.T) {
	scene := vaultScene(t)
	for _, name := range []string{view.Tilted, view.City} {
		o := view.DefaultOptions(name)
		o.Fog, o.Sky, o.Shadows = 0.1, "acid", false
		svg, err := view.Render(scene, o)
		if err != nil {
			t.Fatal(err)
		}
		m, err := hexgrid.ReadGenerationMetadata([]byte(svg))
		if err != nil {
			t.Fatal(err)
		}
		if m.Generator != "vault" || m.Seed != 1<<62+1 {
			t.Errorf("%s: metadata = %q with seed %d, want the vault and its seed", name, m.Generator, m.Seed)
		}
		if _, err := vault.OptionsFromMetadata(m); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		recorded, err := view.FromMetadata(m)
		if err != nil {
			t.Fatal(err)
		}
		again, err := view.Render(scene, recorded)
		if err != nil {
			t.Fatal(err)
		}
		if again != svg {
			t.Errorf("%s: the recorded view does not reproduce the SVG", name)
		}
	}
}

func TestFromMetadataFillsInTheDefaultsOfTheView(t *testing.T) {
	if o, err := view.FromMetadata(hexgrid.GenerationMetadata{}); err != nil || o.Name != view.Flat {
		t.Errorf("view = %q, %v, want flat", o.Name, err)
	}
	o, err := view.FromMetadata(hexgrid.GenerationMetadata{View: []byte(`{"Name":"tilted","Fog":0.7}`)})
	if err != nil {
		t.Fatal(err)
	}
	if o.Fog != 0.7 || o.CameraHeight != view.DefaultOptions(view.Tilted).CameraHeight {
		t.Errorf("fog and camera height = %g, %g, want 0.7 and the tilted default", o.Fog, o.CameraHeight)
	}
	if _, err := view.FromMetadata(hexgrid.GenerationMetadata{View: []byte(`{"Name":"sideways"}`)}); err == nil {
		t.Error("an unknown view gives no error")
	}
}
