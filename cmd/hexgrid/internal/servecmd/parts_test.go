package servecmd

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/screen"
)

// TestScreenPart checks that a part has the resolution that the page needs, and that it
// looks like the same part of the exported picture.
func TestScreenPart(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	preview := postJSON[generateResponse](t, "/api/console/generate", viewRequest("screen", ""))
	if preview.Picture == "" {
		t.Fatal("the preview has no name")
	}
	export := postJSON[generateResponse](t, "/api/console/generate", viewRequest("screen", `, "Screen": {"DPI": 600}`))
	if export.Picture != "" {
		t.Error("the server remembers an exported picture")
	}
	decode := func(data []byte) image.Image {
		picture, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		return picture
	}
	whole := decode(export.Image)

	for _, test := range []struct {
		pixels float64
		dpi    int
	}{{1000, 300}, {1300, 450}, {2400, 600}, {90000, 600}} {
		body := fmt.Sprintf(`{"picture": %q, "part": {"x": 0.3, "y": 0.4, "width": 0.25, "height": 0.2}, "pixels": %g}`, preview.Picture, test.pixels)
		response := postJSON[partResponse](t, "/api/screen/part", body)
		part := decode(response.Image)
		if got, want := float64(part.Bounds().Dx()), response.Part.Width*4*float64(test.dpi); math.Abs(got-want) > 0.01 {
			t.Errorf("for %g pixels, the part is %g pixels wide, want %g", test.pixels, got, want)
		}
		if a := response.Part; a.X > 0.3 || a.Y > 0.4 || a.X+a.Width < 0.55-1e-9 || a.Y+a.Height < 0.6-1e-9 || a.Width > 0.26 || a.Height > 0.21 {
			t.Errorf("the response shows the part %+v", a)
		}
		if test.dpi != 600 {
			continue
		}
		left, top := int(math.Round(response.Part.X*2400)), int(math.Round(response.Part.Y*1800))
		var sum float64
		size := part.Bounds().Size()
		for y := range size.Y {
			for x := range size.X {
				a := color.GrayModel.Convert(part.At(x, y)).(color.Gray).Y
				b := color.GrayModel.Convert(whole.At(left+x, top+y)).(color.Gray).Y
				sum += math.Abs(float64(a) - float64(b))
			}
		}
		if mean := sum / float64(size.X*size.Y); mean > 4 {
			t.Errorf("the part differs from the exported picture by %.2f on average", mean)
		}
	}
}

// TestPartNames checks the names in the JSON of a part. The decoder of Go ignores the case
// of a name, so the other tests would not notice a wrong one, but the pages would.
func TestPartNames(t *testing.T) {
	got, err := json.Marshal(partResponse{Image: []byte{}, Part: partArea{1, 2, 3, 4}})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"image":"","part":{"x":1,"y":2,"width":3,"height":4}}`; string(got) != want {
		t.Errorf("the JSON of a part is %s, want %s", got, want)
	}
}

func TestScreenPartErrors(t *testing.T) {
	for body, status := range map[string]int{
		`{"picture": "unknown", "part": {"x": 0, "y": 0, "width": 1, "height": 1}, "pixels": 100}`:    http.StatusNotFound,
		`{"picture": "unknown", "part": {"x": 0, "y": 0, "width": 0, "height": 1}, "pixels": 100}`:    http.StatusBadRequest,
		`{"picture": "unknown", "part": {"x": -0.1, "y": 0, "width": 1, "height": 1}, "pixels": 100}`: http.StatusBadRequest,
		`{"picture": "unknown", "part": {"x": 0, "y": 0, "width": 1, "height": 1}}`:                   http.StatusBadRequest,
		`text`: http.StatusBadRequest,
	} {
		w := httptest.NewRecorder()
		newServeMux().ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/screen/part", strings.NewReader(body)))
		if w.Code != status {
			t.Errorf("%s: status %d, want %d", body, w.Code, status)
		}
	}
}

func TestPreviewStore(t *testing.T) {
	picture := image.NewRGBA(image.Rect(0, 0, 8, 8))
	o := screen.DefaultOptions()
	o.DPI = 75
	_, around, err := screen.RenderWhole(t.Context(), screen.Pictures{Design: picture, Light: picture}, o)
	if err != nil {
		t.Fatal(err)
	}
	var store previewStore
	add := func(bytes int) string { return store.add(&screenPreview{design: make([]byte, bytes), around: around}) }
	const size = maxPreviewSVGBytes * 3 / 10
	first, second, third := add(size), add(size), add(size)
	if store.get(first) == nil || store.get(second) == nil || store.get(third) == nil {
		t.Fatal("the store forgot a preview that fits")
	}
	// The test used the first preview before the others, so the store forgets it.
	fourth := add(size)
	if store.get(first) != nil || store.get(second) == nil || store.get(fourth) == nil {
		t.Error("the store did not forget the preview that was unused for the longest time")
	}
	large := add(maxPreviewSVGBytes + 1)
	if store.get(large) == nil || store.get(fourth) != nil {
		t.Error("the store must keep only the last preview if that is very large")
	}
	var names []string
	for range maxPreviews + 1 {
		names = append(names, add(1))
	}
	if store.get(names[0]) != nil || store.get(names[1]) == nil {
		t.Errorf("the store does not hold exactly %d previews", maxPreviews)
	}
}

// TestForgottenSurroundings checks that a part looks the same after the server forgot the
// surroundings of its preview.
func TestForgottenSurroundings(t *testing.T) {
	if _, err := exec.LookPath("rsvg-convert"); err != nil {
		t.Skip("rsvg-convert is not installed")
	}
	preview := postJSON[generateResponse](t, "/api/console/generate", viewRequest("screen", ""))
	body := fmt.Sprintf(`{"picture": %q, "part": {"x": 0.3, "y": 0.4, "width": 0.1, "height": 0.1}, "pixels": 1300}`, preview.Picture)
	want := postJSON[partResponse](t, "/api/screen/part", body)
	previews.restore(preview.Picture, nil)
	if got := postJSON[partResponse](t, "/api/screen/part", body); !bytes.Equal(got.Image, want.Image) {
		t.Error("the part differs after the server rendered the surroundings again")
	}
	if previews.get(preview.Picture).around == nil {
		t.Error("the server did not remember the new surroundings")
	}
}
