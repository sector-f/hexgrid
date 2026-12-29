package servecmd

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/goldentest"
)

func postJSON[T any](t *testing.T, path string, body string) T {
	t.Helper()
	w := httptest.NewRecorder()
	newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("POST %s: status %d: %.300s", path, w.Code, w.Body)
	}
	var result T
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	return result
}

func fieldNames(fields []frameField) []string {
	var names []string
	for _, field := range fields {
		names = append(names, field.Name)
	}
	return names
}

func renderLayout(t *testing.T, layout editorRequest) editorRenderResponse {
	t.Helper()
	body, err := json.Marshal(layout)
	if err != nil {
		t.Fatal(err)
	}
	return postJSON[editorRenderResponse](t, "/api/editor/render", string(body))
}

// importVirus generates a virus image with the given options and opens it in the
// editor.
func importVirus(t *testing.T, options string) (generateResponse, editorRequest) {
	t.Helper()
	generated := postJSON[generateResponse](t, "/api/virus/generate", `{"Seed": "7", "SeedSet": true`+options+`}`)
	_, metadata, _ := strings.Cut(generated.SVG, `<metadata id="hexgrid-generation">`)
	metadata, _, _ = strings.Cut(metadata, "</metadata>")
	return generated, postJSON[editorImportResponse](t, "/api/editor/import", html.UnescapeString(metadata)).Layout
}

// drawnFrame returns the part of an SVG that draws the frame.
func drawnFrame(t *testing.T, svg string) string {
	t.Helper()
	_, frame, ok := strings.Cut(svg, `<g id="frame"`)
	if !ok {
		t.Fatal("the SVG has no frame")
	}
	return frame
}

func TestVirusPageDescribesTheFrame(t *testing.T) {
	generated, _ := importVirus(t, `, "Frame": "schematic", "FrameLabels": [{"Name": "HOSTS", "Text": "lots"}, {"Name": "CLIENT", "Text": "Acme"}]`)
	names := fieldNames(generated.Frame)
	if want := []string{"TITLE", "SUBTITLE", "HOSTS", "INFECTED", "SUBNETS", "STEP", "ORIGIN", "TRACE LENGTH", "SEED", "SHEET", "PITCH", "REV"}; !slices.Equal(names, want) {
		t.Errorf("fields = %q, want %q", names, want)
	}
	if hosts := generated.Frame[2].Automatic; hosts == "lots" || hosts == "" {
		t.Errorf("the automatic number of hosts is %q", hosts)
	}
	if frame := drawnFrame(t, generated.SVG); !strings.Contains(frame, ">lots<") || !strings.Contains(frame, ">Acme<") {
		t.Error("the frame lacks the user's labels")
	}
	plain, _ := importVirus(t, "")
	if len(plain.Frame) != 0 || strings.Contains(plain.SVG, `id="frame"`) || strings.Contains(plain.SVG, "Wear") {
		t.Error("an image without a frame describes one")
	}
}

// TestEditorKeepsTheFrame checks that the editor draws the same frame as the
// generator until the user changes the design.
func TestEditorKeepsTheFrame(t *testing.T) {
	generated, layout := importVirus(t, `, "Frame": "schematic", "Wear": 0.3, "FrameLabels": [{"Name": "STEP", "Text": "mine"}, {"Name": "ORIGIN", "Text": ""}]`)
	rendered := renderLayout(t, layout)
	// The color inputs of the page use lowercase hex colors.
	if !strings.EqualFold(drawnFrame(t, rendered.SVG), drawnFrame(t, generated.SVG)) {
		t.Error("the editor draws a different frame")
	}
	mask := func(svg string) string {
		_, rest, _ := strings.Cut(svg, `<mask id="wear-mask"`)
		rest, _, _ = strings.Cut(rest, "</mask>")
		return rest
	}
	if mask(rendered.SVG) == "" || mask(rendered.SVG) != mask(generated.SVG) {
		t.Error("the editor draws different wear")
	}
	if len(rendered.Notices) != 0 || rendered.Design.Scale >= 1 || rendered.Design.X <= 0 {
		t.Errorf("notices = %q, design = %+v", rendered.Notices, rendered.Design)
	}

	// Colors, layer order, and labels do not change the facts.
	recolored := layout
	recolored.Pitch = layout.Pitch
	recolored.Layers = slices.Clone(layout.Layers)
	recolored.Layers[0].Color = "#00ff00"
	recolored.Labels = nil
	if response := renderLayout(t, recolored); len(response.Notices) != 0 {
		t.Errorf("a new color drops facts: %q", response.Notices)
	}
	reordered := layout
	last := len(layout.Layers) - 1
	reordered.Layers = slices.Clone(layout.Layers)
	reordered.Layers[0], reordered.Layers[last] = reordered.Layers[last], reordered.Layers[0]
	swap := func(layer int) int {
		return map[int]int{0: last, last: 0}[layer] + map[bool]int{true: layer}[layer != 0 && layer != last]
	}
	reordered.Components, reordered.Traces, reordered.Labels = slices.Clone(layout.Components), slices.Clone(layout.Traces), nil
	for i := range reordered.Components {
		reordered.Components[i].Layer = swap(reordered.Components[i].Layer)
	}
	for i := range reordered.Traces {
		reordered.Traces[i].Layer = swap(reordered.Traces[i].Layer)
	}
	if response := renderLayout(t, reordered); len(response.Notices) != 0 {
		t.Errorf("a new order of the layers drops facts: %q", response.Notices)
	}

	// Without one of its traces, the design no longer has the same facts.
	edited := layout
	edited.Traces = layout.Traces[1:]
	response := renderLayout(t, edited)
	if len(response.Notices) != 1 || !strings.Contains(response.Notices[0], "HOSTS, INFECTED, SUBNETS, SEED, REV") {
		t.Errorf("notices = %q", response.Notices)
	}
	if names, want := fieldNames(response.Frame), []string{"TITLE", "SUBTITLE", "PARTS", "TRACE LENGTH", "SHEET", "PITCH"}; !slices.Equal(names, want) {
		t.Errorf("fields = %q, want %q", names, want)
	}
	if frame := drawnFrame(t, response.SVG); !strings.Contains(frame, ">mine<") || strings.Contains(frame, ">INFECTED<") {
		t.Error("the frame of the edited design has the wrong labels")
	}
}

// TestEveryGeneratorDescribesItsFrame draws a frame with every generator, and it
// checks that the editor shows the same labels.
func TestEveryGeneratorDescribesItsFrame(t *testing.T) {
	if goldentest.RaceEnabled {
		t.Skip("comparing the output of every generator gains nothing from the race detector, which makes it very slow")
	}
	for _, generator := range []string{
		"breakout", "circuit", "city", "console", "collision", "containment", "contour", "core", "dendrite", "district", "drainage", "fault", "hardware", "hive", "kowloon", "landscape",
		"motherboard", "pcb", "pulse", "rupture", "serpent", "sigil", "stack", "truchet", "vault", "virus", "void",
	} {
		t.Run(generator, func(t *testing.T) {
			t.Parallel()
			path := "/api/" + generator + "/generate"
			options := `{"Seed": "7", "SeedSet": true, "Frame": "schematic", "Wear": 0.2`
			if generator == "landscape" {
				// A small landscape keeps the test short.
				options += `, "Width": 4, "Height": 3, "WorldWidth": 10, "WorldHeight": 10`
			}
			generated := postJSON[generateResponse](t, path, options+`}`)
			facts := 0
			for i, field := range generated.Frame {
				switch field.Name {
				case "TITLE":
					if field.Automatic != strings.ToUpper(generator) {
						t.Errorf("title = %q", field.Automatic)
					}
				case "SUBTITLE", "SEED", "SHEET", "PITCH", "REV":
				default:
					facts++
					// The user needs room for a label of their own.
					if facts > 7 {
						t.Errorf("the frame has too many facts: %+v", generated.Frame[i])
					}
				}
			}
			if facts < 3 {
				t.Errorf("the frame shows only %d facts: %+v", facts, generated.Frame)
			}
			if !strings.Contains(generated.SVG, `id="wear-mask"`) {
				t.Error("the image has no wear")
			}
			if generator == "landscape" || generator == "void" || generator == "hardware" {
				return // The editor cannot open these designs.
			}

			_, metadata, _ := strings.Cut(generated.SVG, `<metadata id="hexgrid-generation">`)
			metadata, _, _ = strings.Cut(metadata, "</metadata>")
			layout := postJSON[editorImportResponse](t, "/api/editor/import", html.UnescapeString(metadata)).Layout
			response := renderLayout(t, layout)
			if !slices.Equal(response.Frame, generated.Frame) || len(response.Notices) != 0 {
				t.Errorf("the editor shows %+v and %q, want %+v", response.Frame, response.Notices, generated.Frame)
			}
		})
	}
}

// TestEditorAddsAFrame adds a frame to an imported design that has none and to a
// drawing by the user.
func TestEditorAddsAFrame(t *testing.T) {
	_, layout := importVirus(t, "")
	if layout.Frame != "none" {
		t.Fatalf("frame = %q", layout.Frame)
	}
	layout.Frame = "hud"
	if names := fieldNames(renderLayout(t, layout).Frame); !slices.Contains(names, "INFECTED") {
		t.Errorf("the frame of a virus image lacks its facts: %q", names)
	}

	own := twoLayerRequest()
	own.Frame = "schematic"
	if response := renderLayout(t, own); response.Frame[0].Automatic != "UNTITLED" || len(response.Notices) != 0 {
		t.Errorf("fields = %+v, notices = %q", response.Frame, response.Notices)
	}
}

func TestEditorRejectsInvalidFrames(t *testing.T) {
	for _, change := range []func(*editorRequest){
		func(r *editorRequest) { r.Frame = "gilded" },
		func(r *editorRequest) { r.FrameColor = `"/>` },
		func(r *editorRequest) { r.Wear = 2 },
		func(r *editorRequest) { r.Frame, r.FrameLabels = "hud", []editorFrameLabel{{Text: "x"}} },
	} {
		request := twoLayerRequest()
		change(&request)
		if status, _ := postEditorRender(t, request); status == http.StatusOK {
			t.Errorf("the editor accepts frame %q, color %q, wear %g, and labels %v", request.Frame, request.FrameColor, request.Wear, request.FrameLabels)
		}
	}
}
