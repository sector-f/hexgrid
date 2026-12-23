package virus

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/genopts"
)

func frameTestOptions() Options {
	o := DefaultOptions()
	o.Seed = new(int64(7))
	return o
}

// TestFrameDoesNotChangeTheDesign checks that a frame and wear leave the layers
// of the scene as they are.
func TestFrameDoesNotChangeTheDesign(t *testing.T) {
	plain, err := GenerateScene(context.Background(), frameTestOptions())
	if err != nil {
		t.Fatal(err)
	}
	for _, style := range []string{"schematic", "hud"} {
		o := frameTestOptions()
		o.Frame, o.Wear = style, 0.5
		framed, err := GenerateScene(context.Background(), o)
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(framed.Layers, plain.Layers) || !reflect.DeepEqual(framed.Options, plain.Options) {
			t.Errorf("the %s frame changes the design", style)
		}
	}
}

// TestFrameFactsDescribeTheDesign counts the hosts and the infected ones in the
// scene.
func TestFrameFactsDescribeTheDesign(t *testing.T) {
	o := frameTestOptions()
	o.Frame = "schematic"
	scene, err := GenerateScene(context.Background(), o)
	if err != nil {
		t.Fatal(err)
	}
	facts := make(map[string]string)
	for _, field := range scene.Frame.Fields {
		facts[field.Name] = field.Text
	}
	hosts, infected := 0, 0
	for _, layer := range scene.Layers {
		if layer.Name == "network" {
			hosts = len(layer.Components)
		}
		if strings.HasSuffix(layer.Name, "-marks") {
			infected += len(layer.Components)
		}
	}
	if want := genopts.Fact("HOSTS", hosts).Text; facts["HOSTS"] != want {
		t.Errorf("hosts = %s, want %s", facts["HOSTS"], want)
	}
	if want := genopts.Fact("INFECTED", infected).Text + " ("; !strings.HasPrefix(facts["INFECTED"], want) {
		t.Errorf("infected = %s, want %s…", facts["INFECTED"], want)
	}
	if facts["STEP"] != "40" || facts["SEED"] != "7" || facts["ORIGIN"] == "" {
		t.Errorf("facts = %v", facts)
	}
}

func TestFrameNeedsStraightSides(t *testing.T) {
	o := frameTestOptions()
	o.Frame, o.BottomWidth = "hud", 6
	var notices []string
	scene, err := GenerateScene(genopts.WithNotices(context.Background(), func(m string) { notices = append(notices, m) }), o)
	if err != nil {
		t.Fatal(err)
	}
	if scene.Frame.Style != "" || !slices.ContainsFunc(notices, func(m string) bool { return strings.Contains(m, "straight sides") }) {
		t.Errorf("frame = %q, notices = %q", scene.Frame.Style, notices)
	}
}

func TestFrameOptionsSurviveTheMetadata(t *testing.T) {
	o := frameTestOptions()
	o.Frame, o.Wear, o.FrameLabels = "hud", 0.25, []hexgrid.FrameLabel{{Name: "TITLE", Text: "x"}, {Name: "STEP"}}
	svg, err := Generate(o)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	got, err := OptionsFromMetadata(metadata)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got.FrameOptions, o.FrameOptions) {
		t.Errorf("frame options = %+v, want %+v", got.FrameOptions, o.FrameOptions)
	}
	for _, change := range []func(*Options){
		func(o *Options) { o.Frame = "gilded" },
		func(o *Options) { o.Wear = 1.5 },
		func(o *Options) { o.FrameLabels = []hexgrid.FrameLabel{{Text: "x"}} },
	} {
		invalid := DefaultOptions()
		change(&invalid)
		if invalid.Validate() == nil {
			t.Errorf("the options %+v are valid", invalid.FrameOptions)
		}
	}
}
