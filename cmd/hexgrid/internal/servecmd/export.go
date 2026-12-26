package servecmd

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rasterize"
	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/screenimage"
	"github.com/sector-f/hexgrid/screen"
)

// maxPictureSVG is the size of the largest SVG that handlePicture accepts. The SVG of a
// large landscape has more than 10 MB.
const maxPictureSVG = 100 << 20

// The resolution of the screen effect is a multiple of screenStep.
const screenStep = 75

// transparentFill is the color of the transparent areas of a design in a JPEG file, which
// has no transparency. It is the background of the preview.
var transparentFill = color.RGBA{0x0b, 0x0b, 0x12, 0xff}

// exportOptions describes the file of a picture.
type exportOptions struct {
	// format is "png" or "jpg".
	format string
	// width is the width of the picture in pixels. The height follows from the proportions
	// of the canvas.
	width int
}

// pictureFile is a picture that a page saves.
type pictureFile struct {
	data        []byte
	contentType string
}

func (f *pictureFile) exported() *pictureFile { return f }

// readExportOptions reads the format and the width from the address of a request. It returns
// nil if the address has no format.
func readExportOptions(query url.Values) (*exportOptions, error) {
	if !query.Has("format") {
		return nil, nil
	}
	o := &exportOptions{format: query.Get("format")}
	if o.format != "png" && o.format != "jpg" {
		return nil, fmt.Errorf("format must be png or jpg")
	}
	var err error
	if o.width, err = strconv.Atoi(query.Get("width")); err != nil || o.width < 1 {
		return nil, fmt.Errorf("width must be a whole number of pixels")
	}
	return o, nil
}

// readExport reads the export options of a request, and it checks all of the view options.
func (v *viewOptions) readExport(r *http.Request) error {
	var err error
	if v.export, err = readExportOptions(r.URL.Query()); err != nil {
		return err
	}
	if v.export != nil && v.View != viewScreen {
		return fmt.Errorf("only the view %q can be exported as a picture", viewScreen)
	}
	return v.validate()
}

// handlePicture converts the SVG in the body of a request to a picture. The page of every
// generator uses it to save the flat design.
func handlePicture(w http.ResponseWriter, r *http.Request) {
	o, err := readExportOptions(r.URL.Query())
	if err == nil && o == nil {
		err = fmt.Errorf("format must be png or jpg")
	}
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	svg, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxPictureSVG))
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "read the SVG: "+err.Error())
		return
	}
	serveInSlot(w, r, func(ctx context.Context) (*pictureFile, error) { return exportDesign(ctx, svg, *o) })
}

// exportDesign returns the picture of an SVG.
func exportDesign(ctx context.Context, svg []byte, o exportOptions) (*pictureFile, error) {
	size, dpi, err := rasterize.SizeForWidth(svg, o.width)
	if err != nil {
		return nil, err
	}
	file, err := rasterize.PNG(ctx, svg, size)
	if err != nil {
		return nil, err
	}
	if o.format == "png" {
		return &pictureFile{screenimage.WithResolution(file, dpi), "image/png"}, nil
	}
	picture, err := png.Decode(bytes.NewReader(file))
	if err != nil {
		return nil, fmt.Errorf("read the output of rsvg-convert: %w", err)
	}
	opaque := image.NewRGBA(picture.Bounds())
	draw.Draw(opaque, opaque.Bounds(), image.NewUniform(transparentFill), image.Point{}, draw.Src)
	draw.Draw(opaque, opaque.Bounds(), picture, picture.Bounds().Min, draw.Over)
	return encodePicture(opaque, o.format, dpi)
}

// screenDPI returns the lowest resolution of the screen effect at which a canvas has at
// least the given number of pixels in its width.
func screenDPI(width float64, pixels int) (int, error) {
	for dpi := screenStep; dpi <= screen.MaxDPI; dpi += screenStep {
		// The size of a picture is rounded.
		if rasterize.Size(width, 1, dpi).X >= pixels {
			return dpi, nil
		}
	}
	return 0, fmt.Errorf("the picture of the screen can be at most %d pixels wide on this canvas, which is %d DPI", rasterize.Size(width, 1, screen.MaxDPI).X, screen.MaxDPI)
}

// exportScreen returns the picture of the screen view at an exact size. The effect supports
// only a few resolutions, so exportScreen renders the picture at the next higher one and
// makes it smaller. The size of the canvas is in inches.
func exportScreen(ctx context.Context, design, light string, width, height float64, s screen.Options, o exportOptions) (*pictureFile, error) {
	var err error
	if s.DPI, err = screenDPI(width, o.width); err != nil {
		return nil, err
	}
	if err := rasterize.CheckSize(width, height, s.DPI); err != nil {
		return nil, err
	}
	if !screenSlots.Acquire(ctx) {
		return nil, ctx.Err()
	}
	defer screenSlots.Release()
	picture, err := screenimage.Render(ctx, []byte(design), []byte(light), s)
	if err != nil {
		return nil, err
	}
	size := image.Pt(o.width, rasterize.HeightForWidth(width, height, o.width))
	return encodePicture(screenimage.Shrink(picture, size), o.format, float64(o.width)/width)
}

func encodePicture(picture image.Image, format string, dpi float64) (*pictureFile, error) {
	if format == "png" {
		data, err := screenimage.EncodePNG(picture, dpi)
		return &pictureFile{data, "image/png"}, err
	}
	data, err := screenimage.EncodeJPEG(picture, dpi)
	return &pictureFile{data, "image/jpeg"}, err
}
