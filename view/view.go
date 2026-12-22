// Package view chooses how to draw a scene. Every scene that a generator or the
// editor makes can be drawn flat, as package hexgrid draws it, or in three
// dimensions, as package skyline draws it. The command line, the generator
// pages, and the editor all use this package, so they offer the same views with
// the same options.
package view

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/skyline"
)

// The names of the views.
const (
	// Flat is the drawing of hexgrid.Render.
	Flat = "flat"
	// Tilted looks at the scene from high above. The ground fills the page.
	Tilted = "tilted"
	// City looks at the scene from the side, with a sky above it.
	City = "city"
)

// Names returns the names of the views.
func Names() []string { return []string{Flat, Tilted, City} }

// Options selects a view and configures it.
type Options struct {
	// Name is Flat, Tilted, or City. If it is empty, the view is flat.
	Name string
	// Options configures the tilted view and the city view. The flat view
	// ignores it.
	skyline.Options
}

// DefaultOptions returns the default options of the view with the given name.
// The tilted view and the city view have the same options with different
// defaults. The flat view has the options of the city view, which it ignores.
func DefaultOptions(name string) Options {
	if name == Tilted {
		return Options{Name: name, Options: skyline.TiltedOptions()}
	}
	return Options{Name: name, Options: skyline.DefaultOptions()}
}

// Normalize fills in the defaults and checks the options. It does not check
// the options that the flat view ignores.
func (o Options) Normalize() (Options, error) {
	switch o.Name = strings.TrimSpace(o.Name); o.Name {
	case "", Flat:
		o.Name = Flat
		return o, nil
	case Tilted, City:
		var err error
		o.Options, err = o.Options.Normalize()
		return o, err
	}
	return o, fmt.Errorf("unknown view %q; use one of %s", o.Name, strings.Join(Names(), ", "))
}

// Render draws the scene and returns the SVG. In the tilted view and the city
// view, the generation metadata of the SVG also records the view, and the seed
// in the metadata selects the parts that do not come from the scene. The flat
// view returns the same SVG as hexgrid.Render.
func Render(scene hexgrid.Scene, options Options) (string, error) {
	o, err := options.Normalize()
	if err != nil {
		return "", err
	}
	if o.Name == Flat {
		return hexgrid.Render(scene)
	}
	if scene.Metadata != "" {
		var m hexgrid.GenerationMetadata
		if err := json.Unmarshal([]byte(scene.Metadata), &m); err != nil {
			return "", fmt.Errorf("decode generation metadata: %w", err)
		}
		o.Seed = m.Seed
		if m.View, err = json.Marshal(o); err != nil {
			return "", fmt.Errorf("encode view: %w", err)
		}
		encoded, err := json.Marshal(m)
		if err != nil {
			return "", fmt.Errorf("encode generation metadata: %w", err)
		}
		scene.Metadata = string(encoded)
	}
	svg, err := skyline.Render(scene, o.Options)
	if err != nil {
		return "", fmt.Errorf("render %s view: %w", o.Name, err)
	}
	return svg, nil
}

// FromMetadata returns the view that the metadata of an SVG records. Metadata
// without a view comes from a flat drawing. Options that the metadata omits keep
// the defaults of the view.
func FromMetadata(m hexgrid.GenerationMetadata) (Options, error) {
	if len(m.View) == 0 {
		return DefaultOptions(Flat), nil
	}
	var named struct{ Name string }
	if err := json.Unmarshal(m.View, &named); err != nil {
		return Options{}, fmt.Errorf("decode view: %w", err)
	}
	o := DefaultOptions(named.Name)
	if err := json.Unmarshal(m.View, &o); err != nil {
		return Options{}, fmt.Errorf("decode view: %w", err)
	}
	return o.Normalize()
}
