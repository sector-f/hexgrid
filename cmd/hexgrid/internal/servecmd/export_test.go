package servecmd

import (
	"bytes"
	"fmt"
	"image"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

// postPicture sends a request for a file and returns the file.
func postPicture(t *testing.T, path, body string) (picture image.Image, format string) {
	t.Helper()
	w := httptest.NewRecorder()
	newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	if w.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %.300s", path, w.Code, w.Body)
	}
	picture, format, err := image.Decode(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	if want := "image/" + format; w.Header().Get("Content-Type") != want {
		t.Errorf("%s: the content type is %q, want %q", path, w.Header().Get("Content-Type"), want)
	}
	return picture, format
}

// TestExactSizes checks that every exported picture has exactly the size of common
// monitors.
func TestExactSizes(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	const design = `{"Width": 12.8, "Height": 7.2, "Seed": "7", "SeedSet": true, "View": "%s"}`
	svg := postJSON[generateResponse](t, "/api/console/generate", fmt.Sprintf(design, "design")).SVG
	for _, test := range []struct{ width, height int }{{1366, 768}, {1920, 1080}, {2560, 1440}} {
		for format, name := range map[string]string{"png": "png", "jpg": "jpeg"} {
			query := fmt.Sprintf("?format=%s&width=%d", format, test.width)
			flat, got := postPicture(t, "/api/picture"+query, svg)
			if size := flat.Bounds().Size(); size != image.Pt(test.width, test.height) || got != name {
				t.Errorf("the flat design is a %s of %v, want a %s of %dx%d", got, size, name, test.width, test.height)
			}
			_, _, _, alpha := flat.At(0, 0).RGBA()
			if transparent := alpha == 0; transparent != (format == "png") {
				t.Errorf("%s: the background is transparent: %t", format, transparent)
			}
		}
		lit, _ := postPicture(t, fmt.Sprintf("/api/console/generate?format=png&width=%d", test.width), fmt.Sprintf(design, "screen"))
		if size := lit.Bounds().Size(); size != image.Pt(test.width, test.height) {
			t.Errorf("the lit screen has a size of %v, want %dx%d", size, test.width, test.height)
		}
	}
}

func TestExportErrors(t *testing.T) {
	const svg = `<svg viewBox="0 0 1000 1000" xmlns="http://www.w3.org/2000/svg"></svg>`
	for _, test := range []struct {
		path, body, want string
		status           int
	}{
		{"/api/picture", svg, "format must be", http.StatusBadRequest},
		{"/api/picture?format=gif&width=10", svg, "format must be", http.StatusBadRequest},
		{"/api/picture?format=png", svg, "width must be", http.StatusBadRequest},
		{"/api/picture?format=png&width=0", svg, "width must be", http.StatusBadRequest},
		{"/api/picture?format=png&width=40000", svg, "megapixels", http.StatusUnprocessableEntity},
		{"/api/picture?format=png&width=10", "text", "not an SVG", http.StatusUnprocessableEntity},
		{"/api/console/generate?format=png&width=10", viewRequest("design", ""), "can be exported", http.StatusBadRequest},
		{"/api/console/generate?format=png&width=2401", viewRequest("screen", ""), "at most 2400 pixels", http.StatusUnprocessableEntity},
		{"/api/editor/render?format=gif&width=10", `{"View": "screen"}`, "format must be", http.StatusBadRequest},
	} {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, test.path, strings.NewReader(test.body)))
		if w.Code != test.status || !strings.Contains(w.Body.String(), test.want) {
			t.Errorf("%s: status %d and body %.200s, want status %d and %q", test.path, w.Code, w.Body, test.status, test.want)
		}
	}
}

func TestScreenDPI(t *testing.T) {
	for _, test := range []struct {
		width        float64
		pixels, want int
	}{{12.8, 1920, 150}, {12.8, 1921, 225}, {12.8, 3840, 300}, {16, 3840, 300}, {17.0667, 2560, 150}, {10, 1, 75}, {10, 6000, 600}} {
		if got, err := screenDPI(test.width, test.pixels); err != nil || got != test.want {
			t.Errorf("a canvas of %g inches with %d pixels has %d DPI (error %v), want %d", test.width, test.pixels, got, err, test.want)
		}
	}
}

// TestRememberedDesigns checks that a remembered design gives the same response as a new
// one, and that only a design with the same settings is remembered.
func TestRememberedDesigns(t *testing.T) {
	bodies := []string{
		viewRequest("light", ""),
		viewRequest("light", `, "Screen": {"Glow": 2}`),
		viewRequest("design", `, "Screen": {"Glow": 2}`),
		viewRequest("light", `, "Light": {"Edges": 0.3}`),
		viewRequest("light", `, "Frame": "hud"`),
	}
	want := make([]generateResponse, len(bodies))
	for i, body := range bodies {
		designs = designStore{}
		want[i] = postJSON[generateResponse](t, "/api/console/generate", body)
	}
	designs = designStore{}
	for range 2 {
		for i, body := range bodies {
			if got := postJSON[generateResponse](t, "/api/console/generate", body); !reflect.DeepEqual(got, want[i]) {
				t.Errorf("request %d gives another response after the server generated other designs", i)
			}
		}
	}
	if len(designs.entries) != 3 {
		t.Errorf("the server remembers %d designs, want 3", len(designs.entries))
	}
	// Without a fixed seed, each request draws a new design.
	if key := designKey("console", defaultConsoleRequest()); key != "" {
		t.Errorf("a request without a seed has the key %q", key)
	}
}
