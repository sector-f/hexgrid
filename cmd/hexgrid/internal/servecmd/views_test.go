package servecmd

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	_ "image/jpeg"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/generators/console"
	"github.com/sector-f/hexgrid/geometry"
)

// viewRequest returns the body of a request for a small console.
func viewRequest(view, more string) string {
	return `{"Width": 4, "Height": 3, "Seed": "7", "SeedSet": true, "BackgroundTiles": "holo", "View": "` + view + `"` + more + `}`
}

var screenRecord = regexp.MustCompile(`,&#34;screen&#34;:\{[^}]*\}`)

// withoutScreen removes the settings of the screen view from the metadata of an SVG
// that a page made. The command line does not record them.
func withoutScreen(t *testing.T, svg string) string {
	t.Helper()
	if n := len(screenRecord.FindAllString(svg, -1)); n != 1 {
		t.Errorf("the SVG records the screen settings %d times, want once", n)
	}
	return screenRecord.ReplaceAllString(svg, "")
}

func TestViews(t *testing.T) {
	design := postJSON[generateResponse](t, "/api/console/generate", viewRequest("design", ""))
	if design.Light != "" || design.Image != nil {
		t.Error("the design view returns more than the design")
	}

	light := postJSON[generateResponse](t, "/api/console/generate", viewRequest("light", ""))
	if light.SVG != design.SVG || light.Image != nil {
		t.Error("the light view changes the design or returns a picture")
	}
	options := console.DefaultOptions()
	options.Width, options.Height, options.BackgroundTiles, options.Seed = 4, 3, "holo", new(int64(7))
	scene, err := console.GenerateScene(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	want, err := hexgrid.RenderLight(scene)
	if err != nil {
		t.Fatal(err)
	}
	if light.Light != want {
		t.Error("the light view does not return the light of the design")
	}
	dark := postJSON[generateResponse](t, "/api/console/generate", viewRequest("light", `, "Light": {"Edges": 0.1}`))
	if dark.Light == light.Light {
		t.Error("the light settings have no effect on the light view")
	}

	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	for _, test := range []struct {
		more          string
		width, height int
	}{
		// A canvas of 12 square inches fits a preview at 300 DPI, which has
		// 1.1 megapixels.
		{"", 1200, 900},
		{`, "Screen": {"DPI": 75, "Glow": 0}`, 300, 225},
	} {
		screen := postJSON[generateResponse](t, "/api/console/generate", viewRequest("screen", test.more))
		// The metadata records the settings, and the rest of the SVG stays the same.
		if drawing := postJSON[generateResponse](t, "/api/console/generate", viewRequest("design", test.more)); screen.SVG != drawing.SVG {
			t.Error("the screen view changes the design")
		}
		config, format, err := image.DecodeConfig(bytes.NewReader(screen.Image))
		if err != nil {
			t.Fatal(err)
		}
		if format != "jpeg" || config.Width != test.width || config.Height != test.height {
			t.Errorf("the picture is a %s of %dx%d pixels, want a jpeg of %dx%d", format, config.Width, config.Height, test.width, test.height)
		}
	}
}

func TestViewErrors(t *testing.T) {
	for want, test := range map[string]struct {
		body   string
		status int
	}{
		"view must be":       {viewRequest("photo", ""), http.StatusBadRequest},
		"grime must be":      {viewRequest("screen", `, "Screen": {"Grime": 3}`), http.StatusBadRequest},
		"multiple of 75":     {viewRequest("screen", `, "Screen": {"DPI": 80}`), http.StatusBadRequest},
		"tube area must be":  {viewRequest("screen", `, "Screen": {"TubeArea": "left"}`), http.StatusBadRequest},
		"unknown field":      {viewRequest("screen", `, "Screen": {"Dirt": 2}`), http.StatusBadRequest},
		"edge light must be": {viewRequest("light", `, "Light": {"Edges": 2}`), http.StatusBadRequest},
		"megapixels":         {`{"Width": 30, "Height": 20, "Pitch": 0.2, "View": "screen", "Screen": {"DPI": 600}}`, http.StatusUnprocessableEntity},
	} {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/console/generate", strings.NewReader(test.body)))
		if w.Code != test.status || !strings.Contains(w.Body.String(), want) {
			t.Errorf("status %d and body %s, want status %d and %q", w.Code, w.Body, test.status, want)
		}
	}
}

// TestScreenWaitsForItsTurn checks that the user can cancel a request for a picture
// while another picture renders.
func TestScreenWaitsForItsTurn(t *testing.T) {
	screenSlots.Acquire(t.Context())
	defer screenSlots.Release()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := screenJPEG(ctx, "", "", 1, 1, defaultViewOptions().Screen); err != context.Canceled {
		t.Errorf("error = %v, want %v", err, context.Canceled)
	}
}

func TestPreviewDPI(t *testing.T) {
	for _, test := range []struct {
		width, height float64
		want          int
	}{{4, 3, 300}, {10, 8, 150}, {12.6, 17.64, 75}, {100, 100, 75}} {
		if got := previewDPI(test.width, test.height); got != test.want {
			t.Errorf("a canvas of %gx%g inches has a preview at %d DPI, want %d", test.width, test.height, got, test.want)
		}
	}
}

// TestScreenAreas checks that a page has the menus for the areas of the effect exactly if its generator
// marks the screens in its designs.
func TestScreenAreas(t *testing.T) {
	for _, category := range generatorCategories {
		for _, generator := range category.Generators {
			if !generator.Screen {
				continue
			}
			w := httptest.NewRecorder()
			newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/"+generator.Name, nil))
			response := postJSON[generateResponse](t, "/api/"+generator.Name+"/generate", `{"Seed": "7", "SeedSet": true, "View": "light"}`)
			_, marked, err := geometry.ReadScreenMap([]byte(response.Light))
			if err != nil {
				t.Errorf("%s: %v", generator.Name, err)
			}
			for _, name := range []string{"Screen.TubeArea", "Screen.GlassArea"} {
				if has := strings.Contains(w.Body.String(), `<select id="`+name+`"`); has != marked {
					t.Errorf("%s: the page has a menu for %s: %t, and the generator marks its screens: %t", generator.Name, name, has, marked)
				}
			}
		}
	}
}

// TestPagesHaveViews checks that a page has the view switch exactly if its API
// knows views, and that each part of such a page belongs to views that exist.
func TestPagesHaveViews(t *testing.T) {
	get := func(path string) string {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w.Body.String()
	}
	views := regexp.MustCompile(` data-views="([^"]*)"`)
	choice := regexp.MustCompile(`<input type="radio" name="view" value="(\w+)"`)
	for path, want := range map[string][]string{"/console": {viewDesign, viewLight, viewScreen}, "/city": {viewDesign, viewLight, viewScreen}, "/kowloon": {viewDesign, viewLight, viewScreen}, "/district": {viewDesign, viewLight, viewScreen}, "/breakout": {viewDesign, viewLight, viewScreen}, "/stack": {viewDesign, viewLight, viewScreen}, "/rupture": {viewDesign, viewLight, viewScreen}, "/containment": {viewDesign, viewLight, viewScreen}, "/void": {viewDesign, viewLight, viewScreen}, "/deco": {viewDesign, viewLight, viewScreen}, "/collision": {viewDesign, viewLight, viewScreen}, "/core": {viewDesign, viewLight, viewScreen}, "/editor": {viewDesign, viewLight, viewScreen}, "/virus": nil} {
		page := get(path)
		var choices []string
		for _, match := range choice.FindAllStringSubmatch(page, -1) {
			choices = append(choices, match[1])
		}
		// The light view is a setting of the screen group instead of a choice.
		if strings.Contains(page, `id="lightOnly"`) {
			choices = slices.Insert(choices, min(1, len(choices)), viewLight)
		}
		if !slices.Equal(choices, want) {
			t.Errorf("%s offers the views %v, want %v", path, choices, want)
		}
		for _, match := range views.FindAllStringSubmatch(page, -1) {
			for name := range strings.FieldsSeq(match[1]) {
				if want != nil && !slices.Contains(want, name) {
					t.Errorf("%s has a part for the view %q, which does not exist", path, name)
				}
			}
		}
		if hasDefaults := strings.Contains(page, `"Screen":`); hasDefaults != (want != nil) {
			t.Errorf("%s: the default request has screen settings: %t", path, hasDefaults)
		}
	}
	// The landing page marks the generators that have the screen view.
	for _, generator := range generatorPages {
		if has := strings.Contains(get("/"+generator.Name), `id="lightOnly"`); has != generator.Screen {
			t.Errorf("%s: Screen is %t, but the page has the screen view: %t", generator.Name, generator.Screen, has)
		}
	}
	var defaults struct{ Screen struct{ DPI int } }
	data, err := json.Marshal(defaultConsoleRequest())
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &defaults); err != nil || defaults.Screen.DPI != 0 {
		t.Errorf("the default resolution is %d (error %v), want 0", defaults.Screen.DPI, err)
	}
}
