package stack

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// lightScene returns a stack with the given light. It has layers of every kind.
func lightScene(t *testing.T, light Light) hexgrid.Scene {
	t.Helper()
	o := DefaultOptions()
	o.Width, o.Height, o.LayerCount, o.Seed = 12, 20, 9, new(int64(5))
	o.BackgroundTiles = genopts.BackgroundTilesShield
	o.Light = light
	scene, err := GenerateScene(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	return scene
}

// brightness returns the total light of the parts of a scene.
func brightness(scene hexgrid.Scene) (sum float64) {
	for _, region := range scene.Regions {
		sum += 1 - region.Dimming
	}
	for _, layer := range scene.Layers {
		for _, c := range layer.Components {
			if !c.Hidden {
				sum += 1 - c.Dimming
			}
		}
		for _, trace := range layer.Traces {
			sum += 1 - trace.Dimming
		}
	}
	return sum
}

// TestLightReachesEveryPart checks that every field of Light lights parts of its
// own, and that no part gives off light without a field.
func TestLightReachesEveryPart(t *testing.T) {
	// The zero Light means the default one, so this light is almost dark.
	const least = 1e-9
	dark := Light{Links: least}
	if sum := brightness(lightScene(t, dark)); sum > 1e-3 {
		t.Errorf("a dark stack has a brightness of %g, want almost 0", sum)
	}
	all := Light{}
	total := 0.0
	for i := range reflect.TypeFor[Light]().NumField() {
		one := dark
		reflect.ValueOf(&one).Elem().Field(i).SetFloat(1)
		reflect.ValueOf(&all).Elem().Field(i).SetFloat(1)
		sum := brightness(lightScene(t, one))
		if sum < 1 {
			t.Errorf("%s lights nothing", reflect.TypeFor[Light]().Field(i).Name)
		}
		total += sum
	}
	if sum := brightness(lightScene(t, all)); sum < total-0.01 || sum > total+0.01 {
		t.Errorf("a fully lit stack has a brightness of %g, want %g, which is the sum of its parts", sum, total)
	}
}

func TestBoxesDifferInLight(t *testing.T) {
	weak, count := 0, 0
	for seed := range int64(20) {
		for _, light := range lightBoxes(40, stageRand(seed, stageLight)) {
			count++
			if light == weakLight {
				weak++
			} else if light < minBoxLight || light > 1 {
				t.Errorf("seed %d: a box has a light of %g", seed, light)
			}
		}
	}
	if share := float64(weak) / float64(count); share < 0.09 || share > 0.19 {
		t.Errorf("a share of %.2f of the boxes is weak, want about %g", share, weakShare)
	}
}

// TestLightDoesNotChangeTheStack checks that the light changes nothing in the SVG
// but the metadata, and that the metadata omits only the default light.
func TestLightDoesNotChangeTheStack(t *testing.T) {
	render := func(scene hexgrid.Scene) string {
		t.Helper()
		svg, err := hexgrid.Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		return svg
	}
	custom := Light{Links: 0.5, Hot: 0.2}
	plain, zero, changed := lightScene(t, DefaultLight()), lightScene(t, Light{}), lightScene(t, custom)
	if strings.Contains(plain.Metadata, `"Light"`) || render(plain) != render(zero) {
		t.Error("the default light changes the SVG")
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(render(changed)))
	if err != nil {
		t.Fatal(err)
	}
	if o, err := OptionsFromMetadata(metadata); err != nil || o.Light != custom {
		t.Errorf("the metadata holds the light %+v (error %v), want %+v", o.Light, err, custom)
	}
	changed.Metadata = plain.Metadata
	if render(plain) != render(changed) {
		t.Error("the light changes the design")
	}
}

func TestInvalidLight(t *testing.T) {
	o := DefaultOptions()
	o.Light.Details = 1.5
	if err := o.Validate(); err == nil || err.Error() != "detail light must be between 0 and 1" {
		t.Errorf("the error is %v", err)
	}
}
