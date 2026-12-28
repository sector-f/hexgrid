package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/breakout"
	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/sector-f/hexgrid/generators/city"
	"github.com/sector-f/hexgrid/generators/collision"
	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/generators/containment"
	"github.com/sector-f/hexgrid/generators/contour"
	"github.com/sector-f/hexgrid/generators/core"
	"github.com/sector-f/hexgrid/generators/dendrite"
	"github.com/sector-f/hexgrid/generators/district"
	"github.com/sector-f/hexgrid/generators/drainage"
	"github.com/sector-f/hexgrid/generators/fault"
	"github.com/sector-f/hexgrid/generators/genopts"
	"github.com/sector-f/hexgrid/generators/hive"
	"github.com/sector-f/hexgrid/generators/kowloon"
	"github.com/sector-f/hexgrid/generators/motherboard"
	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/sector-f/hexgrid/generators/pulse"
	"github.com/sector-f/hexgrid/generators/rupture"
	"github.com/sector-f/hexgrid/generators/serpent"
	"github.com/sector-f/hexgrid/generators/sigil"
	"github.com/sector-f/hexgrid/generators/stack"
	"github.com/sector-f/hexgrid/generators/truchet"
	"github.com/sector-f/hexgrid/generators/vault"
	"github.com/sector-f/hexgrid/generators/virus"
	"github.com/sector-f/hexgrid/internal/goldentest"
)

// defaultScenes returns a function for each generator that builds the scene
// of the generator's default options with a fixed seed.
func defaultScenes() map[string]func() (hexgrid.Scene, error) {
	ctx := context.Background()
	seed := int64(7)
	return map[string]func() (hexgrid.Scene, error){
		"circuit": func() (hexgrid.Scene, error) {
			o := circuit.DefaultOptions()
			// Labels inside components cover the editor's inside labels.
			o.ShowLabels, o.LabelInsideComponents = true, true
			o.Seed = &seed
			scene, _, _, err := circuit.GenerateScene(ctx, o)
			return scene, err
		},
		"pcb": func() (hexgrid.Scene, error) {
			o := pcb.DefaultOptions()
			o.Seed = &seed
			scene, _, _, err := pcb.GenerateScene(ctx, o)
			return scene, err
		},
		"city": func() (hexgrid.Scene, error) {
			o := city.DefaultOptions()
			o.Seed = &seed
			return city.GenerateScene(ctx, o)
		},
		"kowloon": func() (hexgrid.Scene, error) {
			o := kowloon.DefaultOptions()
			o.Seed = &seed
			return kowloon.GenerateScene(ctx, o)
		},
		"console": func() (hexgrid.Scene, error) {
			o := console.DefaultOptions()
			o.Seed = &seed
			return console.GenerateScene(ctx, o)
		},
		"serpent": func() (hexgrid.Scene, error) {
			o := serpent.DefaultOptions()
			o.Seed = &seed
			return serpent.GenerateScene(ctx, o)
		},
		"core": func() (hexgrid.Scene, error) {
			o := core.DefaultOptions()
			o.Seed = &seed
			return core.GenerateScene(ctx, o)
		},
		"breakout": func() (hexgrid.Scene, error) {
			o := breakout.DefaultOptions()
			o.Seed = &seed
			return breakout.GenerateScene(ctx, o)
		},
		"rupture": func() (hexgrid.Scene, error) {
			o := rupture.DefaultOptions()
			o.Seed = &seed
			return rupture.GenerateScene(ctx, o)
		},
		"containment": func() (hexgrid.Scene, error) {
			o := containment.DefaultOptions()
			o.Seed = &seed
			return containment.GenerateScene(ctx, o)
		},
		"collision": func() (hexgrid.Scene, error) {
			o := collision.DefaultOptions()
			o.Seed = &seed
			return collision.GenerateScene(ctx, o)
		},
		"stack": func() (hexgrid.Scene, error) {
			o := stack.DefaultOptions()
			o.Seed = &seed
			return stack.GenerateScene(ctx, o)
		},
		"district": func() (hexgrid.Scene, error) {
			o := district.DefaultOptions()
			o.Seed = &seed
			return district.GenerateScene(ctx, o)
		},
		"truchet": func() (hexgrid.Scene, error) {
			o := truchet.DefaultOptions()
			o.Seed = &seed
			return truchet.GenerateScene(ctx, o)
		},
		"drainage": func() (hexgrid.Scene, error) {
			o := drainage.DefaultOptions()
			o.Seed = &seed
			return drainage.GenerateScene(ctx, o)
		},
		"dendrite": func() (hexgrid.Scene, error) {
			o := dendrite.DefaultOptions()
			o.Seed = &seed
			return dendrite.GenerateScene(ctx, o)
		},
		"vault": func() (hexgrid.Scene, error) {
			o := vault.DefaultOptions()
			o.Seed = &seed
			return vault.GenerateScene(ctx, o)
		},
		"sigil": func() (hexgrid.Scene, error) {
			o := sigil.DefaultOptions()
			o.Seed = &seed
			return sigil.GenerateScene(ctx, o)
		},
		"hive": func() (hexgrid.Scene, error) {
			o := hive.DefaultOptions()
			o.Seed = &seed
			return hive.GenerateScene(ctx, o)
		},
		"contour": func() (hexgrid.Scene, error) {
			o := contour.DefaultOptions()
			o.Seed = &seed
			return contour.GenerateScene(ctx, o)
		},
		"fault": func() (hexgrid.Scene, error) {
			o := fault.DefaultOptions()
			o.Seed = &seed
			return fault.GenerateScene(ctx, o)
		},
		"pulse": func() (hexgrid.Scene, error) {
			o := pulse.DefaultOptions()
			o.Seed = &seed
			return pulse.GenerateScene(ctx, o)
		},
		"virus": func() (hexgrid.Scene, error) {
			o := virus.DefaultOptions()
			o.Seed = &seed
			return virus.GenerateScene(ctx, o)
		},
		"motherboard": func() (hexgrid.Scene, error) {
			o := motherboard.DefaultOptions()
			o.Seed = &seed
			return motherboard.GenerateScene(ctx, o)
		},
	}
}

// placedLabelSet renders a scene and returns the text and bounds of each label
// that the renderer places, as a set.
func placedLabelSet(t *testing.T, scene hexgrid.Scene) map[string]bool {
	t.Helper()
	visual, err := hexgrid.BuildGeometry(scene)
	if err != nil {
		t.Fatal(err)
	}
	set := make(map[string]bool)
	for _, layer := range visual.Layers {
		for _, label := range layer.Labels {
			set[fmt.Sprintf("%s %v %.6f", label.Text, label.Inside, label.Bounds)] = true
		}
	}
	return set
}

func sceneMetadata(t *testing.T, scene hexgrid.Scene) hexgrid.GenerationMetadata {
	t.Helper()
	var m hexgrid.GenerationMetadata
	if err := json.Unmarshal([]byte(scene.Metadata), &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// drawnByLayer returns the components that each layer of a scene draws, by
// position, and the traces of each layer.
func drawnByLayer(scene hexgrid.Scene) ([]map[hexgrid.GridPosition]hexgrid.GridComponent, [][]hexgrid.GridTrace) {
	var components []map[hexgrid.GridPosition]hexgrid.GridComponent
	var traces [][]hexgrid.GridTrace
	for _, l := range scene.Layers {
		drawn := make(map[hexgrid.GridPosition]hexgrid.GridComponent)
		for _, c := range l.Components {
			if !c.Hidden {
				drawn[c.Position] = c
			}
		}
		components = append(components, drawn)
		traces = append(traces, l.Traces)
	}
	return components, traces
}

// TestEditorImportMatchesEveryGenerator checks that the import of each
// generator's output regenerates the same scene, and that the layout draws the
// same components and traces in the same layers.
func TestEditorImportMatchesEveryGenerator(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("comparing the output of every generator gains nothing from the race detector, which makes it very slow")
	}
	scenes := defaultScenes()
	if len(scenes) != len(sceneImporters) {
		t.Fatalf("the test covers %d generators, and the import covers %d", len(scenes), len(sceneImporters))
	}
	for name, build := range scenes {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			original, err := build()
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			imported, warnings, err := sceneImporters[name](context.Background(), sceneMetadata(t, original))
			if err != nil {
				t.Fatalf("%s: import: %v", name, err)
			}
			if !reflect.DeepEqual(imported, original) {
				t.Errorf("%s: the import regenerated a different scene", name)
			}
			layout, conversionWarnings, err := layoutFromScene(imported)
			if err != nil {
				t.Fatalf("%s: convert the scene: %v", name, err)
			}
			if len(warnings)+len(conversionWarnings) > 0 {
				t.Errorf("%s: warnings = %q, want none", name, append(warnings, conversionWarnings...))
			}

			wantComponents, wantTraces := drawnByLayer(original)
			for layer := range wantComponents {
				gotComponents := make(map[hexgrid.GridPosition]hexgrid.GridComponent)
				for _, c := range layout.Components {
					if c.Layer == layer {
						position := hexgrid.GridPosition{Q: c.Q, R: c.R}
						gotComponents[position] = hexgrid.GridComponent{Position: position, Style: editorComponentStyles[c.Style], RadiusScale: c.Scale, Dimming: c.Dimming}
					}
				}
				want := make(map[hexgrid.GridPosition]hexgrid.GridComponent)
				for position, c := range wantComponents[layer] {
					if c.RadiusScale == 0 {
						c.RadiusScale = 1
					}
					c.Dimming = editorDimming(c.Dimming)
					want[position] = c
				}
				if !reflect.DeepEqual(gotComponents, want) {
					t.Errorf("%s: layer %d holds %d components, want the %d that the scene draws", name, layer, len(gotComponents), len(want))
				}

				var gotTraces []hexgrid.GridTrace
				for _, tr := range layout.Traces {
					if tr.Layer == layer {
						path := make([]hexgrid.GridPosition, len(tr.Path))
						for i, p := range tr.Path {
							path[i] = p.grid()
						}
						gotTraces = append(gotTraces, hexgrid.GridTrace{Start: tr.Start.grid(), Path: path, Lines: tr.Lines, HideTerminal: tr.HideTerminal, Dimming: tr.Dimming})
					}
				}
				drawnTraces := slices.Clone(wantTraces[layer])
				for i := range drawnTraces {
					drawnTraces[i].Dimming = editorDimming(drawnTraces[i].Dimming)
				}
				if !reflect.DeepEqual(gotTraces, drawnTraces) {
					t.Errorf("%s: layer %d holds %d traces, want the %d of the scene", name, layer, len(gotTraces), len(drawnTraces))
				}
			}

			scene, err := layout.scene()
			if err != nil {
				t.Fatalf("%s: the layout does not render: %v", name, err)
			}
			if _, err := hexgrid.Render(scene); err != nil {
				t.Errorf("%s: render the layout: %v", name, err)
			}

			if got, want := placedLabelSet(t, scene), placedLabelSet(t, original); !reflect.DeepEqual(got, want) {
				t.Errorf("%s: the layout places %d labels, want the %d labels of the scene in the same places", name, len(got), len(want))
			}
		})
	}
}

// TestEditorKeepsLight checks that the light of a console survives the import and
// the JSON of the layout. The rounding can change a color by one step.
func TestEditorKeepsLight(t *testing.T) {
	o := console.DefaultOptions()
	o.Seed, o.BackgroundTiles = new(int64(4)), genopts.BackgroundTilesHolo
	original, err := console.GenerateScene(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	layout, _, err := layoutFromScene(original)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(layout)
	if err != nil {
		t.Fatal(err)
	}
	request, err := decodeEditorRequest(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	scene, err := request.scene()
	if err != nil {
		t.Fatal(err)
	}
	// dimmings lists the dimming of every part that a scene draws, in order.
	dimmings := func(scene hexgrid.Scene) []float64 {
		var all []float64
		for _, region := range scene.Regions {
			all = append(all, region.Dimming)
		}
		components, traces := drawnByLayer(scene)
		for i := range components {
			for _, c := range components[i] {
				all = append(all, c.Dimming)
			}
			for _, trace := range traces[i] {
				all = append(all, trace.Dimming)
			}
		}
		slices.Sort(all)
		return all
	}
	got, want := dimmings(scene), dimmings(original)
	if len(got) != len(want) || slices.Max(want) == 0 {
		t.Fatalf("the layout has %d parts with a dimming, want %d, and some must be dimmed", len(got), len(want))
	}
	for i := range got {
		if math.Abs(got[i]-want[i]) > 1e-4 {
			t.Fatalf("a part has a dimming of %g, want %g", got[i], want[i])
		}
	}
}

func TestEditorRejectsInvalidDimming(t *testing.T) {
	for name, change := range map[string]func(r *editorRequest){
		"component": func(r *editorRequest) { r.Components[0].Dimming = 1.5 },
		"trace":     func(r *editorRequest) { r.Traces[0].Dimming = -1 },
		"region":    func(r *editorRequest) { r.Regions[0].Dimming = 2 },
		"layer":     func(r *editorRequest) { r.Layers[1].Dimming = 2 },
		"tile":      func(r *editorRequest) { r.TileBrightness = -0.1 },
	} {
		r := defaultEditorRequest()
		r.Components = []editorComponent{{Style: "single", Scale: 1}}
		r.Traces = []editorTrace{{Path: []editorPosition{{Q: 3}}, Lines: 1}}
		r.Regions = []editorRegion{{Color: "#ffffff", Runs: []editorRegionRun{{0, 0, 1, 1}}}}
		if _, err := r.scene(); err != nil {
			t.Fatal(err)
		}
		change(&r)
		if _, err := r.scene(); err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), "must be between 0 and 1") {
			t.Errorf("the error for an invalid %s is %v", name, err)
		}
	}
}

func TestLayoutFromSceneKeepsTheDrawnComponents(t *testing.T) {
	at := func(q, r int) hexgrid.GridPosition { return hexgrid.GridPosition{Q: q, R: r} }
	component := func(p hexgrid.GridPosition, hidden bool) hexgrid.GridComponent {
		return hexgrid.GridComponent{Position: p, Style: hexgrid.ComponentStyleDouble, Hidden: hidden}
	}
	options := hexgrid.DefaultOptions()
	options.Background = ""
	scene := hexgrid.Scene{
		Options: options,
		Layers: []hexgrid.Layer{{
			Name: "base",
			Components: []hexgrid.GridComponent{
				component(at(0, 0), false),
				component(at(3, 0), true),
				component(at(-3, 0), false),
				// No layer draws this component, and no trace uses it.
				component(at(3, 3), true),
			},
			Traces: []hexgrid.GridTrace{{Start: at(0, 0), Path: []hexgrid.GridPosition{at(3, 0)}, Lines: 1, HideTerminal: true}},
			Labels: []hexgrid.GridLabelRequest{{
				Component:  at(0, 0),
				Candidates: []hexgrid.GridLabelCandidate{{Text: "U", SideOrder: []int{4}}},
				Numbered:   true,
				Gap:        0.02,
				Padding:    0.004,
				ObjectGap:  0.008,
			}},
		}, {
			Name:  "inter-cluster",
			Color: "#ff0000",
			Components: []hexgrid.GridComponent{
				component(at(0, 0), true),
				component(at(3, 0), false),
				// Both layers draw this component.
				component(at(-3, 0), false),
				// No layer draws this component, but a trace ends at it.
				component(at(0, 3), true),
			},
			Traces: []hexgrid.GridTrace{{Start: at(0, 0), Path: []hexgrid.GridPosition{at(0, 3)}, Lines: 1}},
		}},
	}

	layout, warnings, err := layoutFromScene(scene)
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, l := range layout.Layers {
		names = append(names, l.Name)
	}
	if want := []string{"Base", "Inter-cluster", importedAnchorLayerName}; !reflect.DeepEqual(names, want) {
		t.Errorf("layers = %q, want %q", names, want)
	}
	if !layout.Layers[2].Hidden {
		t.Error("the anchor layer is visible")
	}
	if layout.Background != "none" {
		t.Errorf("background = %q, want none for an empty background", layout.Background)
	}
	wantComponents := []editorComponent{
		{Q: 0, R: 0, Style: "double", Scale: 1, Layer: 0},
		{Q: -3, R: 0, Style: "double", Scale: 1, Layer: 0},
		{Q: 3, R: 0, Style: "double", Scale: 1, Layer: 1},
		{Q: -3, R: 0, Style: "double", Scale: 1, Layer: 1},
		{Q: 0, R: 3, Style: "double", Scale: 1, Layer: 2},
	}
	if !reflect.DeepEqual(layout.Components, wantComponents) {
		t.Errorf("components = %+v, want %+v", layout.Components, wantComponents)
	}
	if len(layout.Traces) != 2 || layout.Traces[0].Layer != 0 || layout.Traces[1].Layer != 1 {
		t.Errorf("traces = %+v, want one trace in each of the first two layers", layout.Traces)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %q, want none", warnings)
	}
	// Geometry side 4 faces west in the pointy orientation, which is the
	// direction (-1, 0), the editor's side 3.
	if want := []editorLabel{{Q: 0, R: 0, Layer: 0, Side: 3, Text: "U 1"}}; !reflect.DeepEqual(layout.Labels, want) {
		t.Errorf("labels = %+v, want %+v", layout.Labels, want)
	}
	if layout.LabelGap != 0.02 || layout.LabelPadding != 0.004 || layout.LabelObjectGap != 0.008 {
		t.Errorf("label spacing = %v, %v, %v, want the spacing of the request", layout.LabelGap, layout.LabelPadding, layout.LabelObjectGap)
	}

	rendered, err := layout.scene()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := hexgrid.Render(rendered); err != nil {
		t.Fatal(err)
	}
}

func postImport(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()
	response := httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/editor/import", strings.NewReader(body)))
	return response
}

func TestEditorImportWarnsAboutAVersionMismatch(t *testing.T) {
	original, err := defaultScenes()["vault"]()
	if err != nil {
		t.Fatal(err)
	}
	metadata := sceneMetadata(t, original)
	metadata.AlgorithmVersion = 99
	body, err := json.Marshal(metadata)
	if err != nil {
		t.Fatal(err)
	}

	response := postImport(t, string(body))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	var got editorImportResponse
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if len(got.Warnings) != 1 || !strings.Contains(got.Warnings[0], "different version of the vault generator") {
		t.Errorf("warnings = %q, want one about the version", got.Warnings)
	}
	if len(got.Layout.Components) == 0 || len(got.Layout.Layers) < 2 {
		t.Errorf("the layout has %d components and %d layers, want the vault map", len(got.Layout.Components), len(got.Layout.Layers))
	}
}

// A large design makes a layout that is larger than the request limit of the generators.
// The render endpoint must still accept it.
func TestEditorRendersALargeImportedDesign(t *testing.T) {
	seed := int64(7)
	options := breakout.DefaultOptions()
	options.Width, options.Height, options.Seed = 18, 24, &seed
	scene, err := breakout.GenerateScene(context.Background(), options)
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(sceneMetadata(t, scene))
	if err != nil {
		t.Fatal(err)
	}
	response := postImport(t, string(body))
	if response.Code != http.StatusOK {
		t.Fatalf("import: status = %d, want %d: %s", response.Code, http.StatusOK, response.Body)
	}
	var imported struct {
		Layout json.RawMessage `json:"layout"`
	}
	if err := json.NewDecoder(response.Body).Decode(&imported); err != nil {
		t.Fatal(err)
	}
	if len(imported.Layout) <= maxRequestBody {
		t.Fatalf("the layout has %d bytes, so it does not test a request larger than %d bytes", len(imported.Layout), maxRequestBody)
	}

	response = httptest.NewRecorder()
	newServeMux().ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/editor/render", bytes.NewReader(imported.Layout)))

	if response.Code != http.StatusOK {
		t.Errorf("render: status = %d, want %d: %.200s", response.Code, http.StatusOK, response.Body)
	}
}

func TestFitsRenderRequest(t *testing.T) {
	layout := defaultEditorRequest()
	if fits, err := fitsRenderRequest(layout); err != nil || !fits {
		t.Errorf("the default layout: fits = %v, err = %v, want true and no error", fits, err)
	}
	layout.Regions = []editorRegion{{Color: "#ffffff", Runs: make([]editorRegionRun, maxEditorRequestBody/len("[0,0,0,0]"))}}
	if fits, err := fitsRenderRequest(layout); err != nil || fits {
		t.Errorf("a layout above the limit: fits = %v, err = %v, want false and no error", fits, err)
	}
}

func TestEditorImportRejectsInvalidMetadata(t *testing.T) {
	original, err := defaultScenes()["vault"]()
	if err != nil {
		t.Fatal(err)
	}
	metadata := sceneMetadata(t, original)
	var options map[string]any
	if err := json.Unmarshal(metadata.Options, &options); err != nil {
		t.Fatal(err)
	}
	options["Width"] = 101
	metadata.Options, err = json.Marshal(options)
	if err != nil {
		t.Fatal(err)
	}
	tooWide, err := json.Marshal(metadata)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		body   string
		status int
		want   string
	}{
		{"editor", `{"generator":"editor","algorithmVersion":1,"seed":0,"options":{}}`, http.StatusBadRequest, `cannot import an SVG from the "editor" generator`},
		{"unknown generator", `{"generator":"mosaic","algorithmVersion":1,"seed":0,"options":{}}`, http.StatusBadRequest, `"mosaic" generator`},
		{"unknown field", `{"generator":"vault","extra":1}`, http.StatusBadRequest, "invalid request"},
		{"web limit", string(tooWide), http.StatusUnprocessableEntity, "cannot exceed 100 inches"},
	}
	for _, tt := range tests {
		response := postImport(t, tt.body)
		var got struct {
			Error string `json:"error"`
		}
		if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if response.Code != tt.status || !strings.Contains(got.Error, tt.want) {
			t.Errorf("%s: status %d and error %q, want status %d and an error that contains %q", tt.name, response.Code, got.Error, tt.status, tt.want)
		}
	}
}
