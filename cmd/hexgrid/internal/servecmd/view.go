package servecmd

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/skyline"
	"github.com/sector-f/hexgrid/view"
)

//go:embed web/view.html
var viewFieldsHTML string

// viewData is the data of the viewFields template, which every generator page
// with more than one view and the editor include. The script view.js reads it in
// its JSON form.
type viewData struct {
	// Defaults maps the name of each view to its default options.
	Defaults map[string]view.Options
	Skies    []skyline.Sky
}

// pageViews returns the data of the View section of the page with the given
// name, or nil if the page has only the flat view. A landscape is a picture in
// perspective already, so its dots have no ground to stand on.
func pageViews(page string) *viewData {
	if page == landscapeTemplate.Name() {
		return nil
	}
	data := &viewData{Defaults: map[string]view.Options{}, Skies: skyline.Skies()}
	for _, name := range view.Names() {
		data.Defaults[name] = view.DefaultOptions(name)
	}
	return data
}

// viewRequest is the part of a request that chooses the view. The requests of
// the generator pages and of the editor embed it.
type viewRequest struct {
	// View is the JSON form of a view.Options. If it is empty, the view is
	// flat. Options that it omits keep the defaults of the view that it names,
	// which options can apply only once it knows the name.
	View json.RawMessage `json:"view,omitempty"`
}

// viewOptions decodes and checks the view.
func (r viewRequest) viewOptions() (view.Options, error) {
	if len(r.View) == 0 {
		return view.DefaultOptions(view.Flat), nil
	}
	var named struct{ Name string }
	if err := json.Unmarshal(r.View, &named); err != nil {
		return view.Options{}, fmt.Errorf("invalid view: %w", err)
	}
	o := view.DefaultOptions(named.Name)
	if err := decodeJSON(bytes.NewReader(r.View), &o); err != nil {
		return view.Options{}, fmt.Errorf("invalid view: %w", err)
	}
	return o.Normalize()
}

// serveScene waits for a generation slot, calls generate, draws the scene in the
// view that the request chooses, and writes either the SVG or an error to w.
func serveScene(w http.ResponseWriter, r *http.Request, request viewRequest, generate func(context.Context) (hexgrid.Scene, error)) {
	options, err := request.viewOptions()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}
	serveGeneration(w, r, func(ctx context.Context) (string, error) {
		scene, err := generate(ctx)
		if err != nil {
			return "", err
		}
		return view.Render(scene, options)
	})
}
