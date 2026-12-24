package kowloon

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

// lightScene returns a picture with the given light that has parts of every kind.
func lightScene(t *testing.T, light Light) hexgrid.Scene {
	t.Helper()
	o := testOptions(PlaceInsideCorner, 5)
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
			sum += 1 - c.Dimming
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
	t.Parallel()
	// The zero Light means the default one, so this light is almost dark.
	const least = 1e-9
	dark := Light{Signs: least}
	if sum := brightness(lightScene(t, dark)); sum > 1e-3 {
		t.Errorf("a dark picture has a brightness of %g, want almost 0", sum)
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
		t.Errorf("a fully lit picture has a brightness of %g, want %g, which is the sum of its parts", sum, total)
	}
}

// TestMarksFitTheirParts checks that no mark is brighter than its part, so that the
// default light changes none of them.
func TestMarksFitTheirParts(t *testing.T) {
	usual := DefaultLight().of()
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			t.Parallel()
			for seed := range int64(4) {
				town := testTown(t, testOptions(place, seed))
				check := func(m mark) {
					if m.light > usual[m.part]+1e-9 || m.light <= 0 {
						t.Errorf("seed %d: a mark of part %d has a light of %g, want more than 0 and at most %g", seed, m.part, m.light, usual[m.part])
					}
				}
				for _, m := range town.lines {
					check(m)
				}
				for _, d := range town.dots {
					check(d.mark)
				}
			}
		})
	}
}

// TestLightDoesNotChangeThePicture checks that the light changes nothing in the SVG
// but the metadata, and that the metadata omits only the default light.
func TestLightDoesNotChangeThePicture(t *testing.T) {
	t.Parallel()
	render := func(scene hexgrid.Scene) string {
		t.Helper()
		svg, err := hexgrid.Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		return svg
	}
	custom := Light{Signs: 0.5, Ground: 0.2}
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
	o.Light.Shops = 1.5
	if err := o.Validate(); err == nil || err.Error() != "shop light must be between 0 and 1" {
		t.Errorf("the error is %v", err)
	}
}
