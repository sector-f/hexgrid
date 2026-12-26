package servecmd

import (
	"context"
	"crypto/rand"
	"errors"
	"image"
	"math"
	"net/http"
	"slices"
	"sync"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rasterize"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/screenimage"
	"github.com/sector-f/hexgrid/screen"
)

// maxPreviewBytes is how much memory the server uses for the surroundings of the previews
// of the screen view. Those of a picture of 10 by 14 inches need about 40 MB. The server
// always remembers those of the last preview, even if they need more.
const maxPreviewBytes = 160_000_000

// The server remembers the last maxPreviews previews without their surroundings, as long as
// their SVGs need at most maxPreviewSVGBytes. It can render the surroundings again.
const (
	maxPreviews        = 64
	maxPreviewSVGBytes = 60_000_000
)

// partResolutions lists the resolutions of the parts of a picture, from low to high.
var partResolutions = [...]int{150, 225, 300, 450, screen.MaxDPI}

// screenPreview is what the server remembers of a preview of the screen view, so that it
// can render parts of the picture at a higher resolution.
type screenPreview struct {
	name string
	// design and light are the SVGs of the picture. The size is in inches.
	design, light []byte
	width, height float64
	// options holds the settings of the preview, with its resolution.
	options screen.Options
	// around is nil if the server forgot the surroundings.
	around *screen.Surroundings
}

// previewStore holds the previews that the pages asked for last. Its zero value is empty.
type previewStore struct {
	mutex sync.Mutex
	// previews starts with the one that was used last.
	previews []*screenPreview
}

var previews previewStore

// add stores a preview and returns its new name.
func (s *previewStore) add(p *screenPreview) string {
	p.name = rand.Text()
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.previews = slices.Insert(s.previews, 0, p)
	s.trim()
	return p.name
}

// trim forgets what nobody used for the longest time if everything needs too much memory:
// first the surroundings, and then the previews.
func (s *previewStore) trim() {
	surroundings, svgs := 0, 0
	for i, p := range s.previews {
		if p.around != nil {
			if surroundings += p.around.Bytes(); i > 0 && surroundings > maxPreviewBytes {
				p.around = nil
			}
		}
		if svgs += len(p.design) + len(p.light); i > 0 && (svgs > maxPreviewSVGBytes || i >= maxPreviews) {
			clear(s.previews[i:])
			s.previews = s.previews[:i]
			return
		}
	}
}

// get returns a copy of the preview with a name, or nil if the server does not remember it.
func (s *previewStore) get(name string) *screenPreview {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	i := slices.IndexFunc(s.previews, func(p *screenPreview) bool { return p.name == name })
	if i < 0 {
		return nil
	}
	p := s.previews[i]
	s.previews = slices.Insert(slices.Delete(s.previews, i, i+1), 0, p)
	result := *p
	return &result
}

// restore stores the surroundings of a preview again.
func (s *previewStore) restore(name string, around *screen.Surroundings) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, p := range s.previews {
		if p.name == name {
			p.around = around
		}
	}
	s.trim()
}

// partArea is a part of a picture, in shares of the size of the picture from 0 to 1.
type partArea struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
}

// partRequest asks for a part of a picture.
type partRequest struct {
	// Picture is the name from the response with the preview.
	Picture string
	Part    partArea
	// Pixels is how many pixels the whole width of the picture has at the resolution
	// that the page wants.
	Pixels float64
}

// partResponse holds a part of a picture. The part is slightly larger than the page asked
// for, because its edges are on pixels.
type partResponse struct {
	Image []byte   `json:"image"`
	Part  partArea `json:"part"`
}

// handleScreenPart renders a part of a preview of the screen view at the resolution at
// which the page shows it, or at the highest one that the effect supports.
func handleScreenPart(w http.ResponseWriter, r *http.Request) {
	var request partRequest
	if err := decodeJSON(http.MaxBytesReader(w, r.Body, maxRequestBody), &request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}
	a := request.Part
	// The negated comparison also rejects NaN.
	if !(a.X >= 0 && a.Y >= 0 && a.Width > 0 && a.Height > 0 && a.X < 1 && a.Y < 1 && request.Pixels > 0) {
		writeJSONError(w, http.StatusBadRequest, "the part must be inside the picture")
		return
	}
	preview := previews.get(request.Picture)
	if preview == nil {
		writeJSONError(w, http.StatusNotFound, "the server does not have this picture anymore")
		return
	}
	serveInSlot(w, r, func(ctx context.Context) (partResponse, error) { return preview.render(ctx, a, request.Pixels) })
}

func (p *screenPreview) render(ctx context.Context, a partArea, pixels float64) (partResponse, error) {
	dpi := partResolutions[len(partResolutions)-1]
	for _, resolution := range partResolutions {
		if float64(resolution)*p.width >= pixels {
			dpi = resolution
			break
		}
	}
	whole := rasterize.Size(p.width, p.height, dpi)
	x, y := float64(whole.X), float64(whole.Y)
	bounds := image.Rect(
		int(a.X*x), int(a.Y*y),
		int(math.Ceil(min(a.X+a.Width, 1)*x)), int(math.Ceil(min(a.Y+a.Height, 1)*y)),
	)
	if bounds.Empty() {
		return partResponse{}, errors.New("the part is empty")
	}
	if !screenSlots.Acquire(ctx) {
		return partResponse{}, ctx.Err()
	}
	defer screenSlots.Release()
	if p.around == nil {
		var err error
		if _, p.around, err = screenimage.RenderWhole(ctx, &previewDrawings, p.design, p.light, p.options); err != nil {
			return partResponse{}, err
		}
		previews.restore(p.name, p.around)
	}
	picture, err := screenimage.RenderPart(ctx, &previewDrawings, p.design, p.light, p.around, screen.Part{DPI: dpi, Whole: whole, Bounds: bounds})
	if err != nil {
		return partResponse{}, err
	}
	encoded, err := screenimage.EncodeJPEG(picture, float64(dpi))
	return partResponse{Image: encoded, Part: partArea{
		X: float64(bounds.Min.X) / x, Y: float64(bounds.Min.Y) / y,
		Width: float64(bounds.Dx()) / x, Height: float64(bounds.Dy()) / y,
	}}, err
}
