package servecmd

import (
	"cmp"
	_ "embed"
	"fmt"
	"html/template"
	"strings"

	"github.com/sector-f/hexgrid/generators/genopts"
)

//go:embed web/presets.html
var colorPresetsHTML string

//go:embed web/nav.html
var generatorNavHTML string

//go:embed web/page.html
var pageStyleHTML string

//go:embed web/layout.html
var generatorLayoutHTML string

//go:embed web/fields.html
var sharedFieldsHTML string

// colorPreset is a named palette in the color preset menu of the generator
// pages. The page script reads each preset in its JSON form.
type colorPreset struct {
	// Name is the value of the preset's menu option.
	Name string `json:"name"`
	// Label is the text of the preset's menu option.
	Label string `json:"label"`
	// Base, Accent, and Grid are colors in the form #rrggbb. Each page decides
	// which of its color inputs receives each of these colors.
	Base   string `json:"base"`
	Accent string `json:"accent"`
	Grid   string `json:"grid"`
	// Second, Third, Fourth, and Lamp are the other colors of a page that has more than two.
	Second string `json:"second,omitempty"`
	Third  string `json:"third,omitempty"`
	Fourth string `json:"fourth,omitempty"`
	Lamp   string `json:"lamp,omitempty"`
	// Background is a color in the form #rrggbb. If it is empty, the preset
	// selects a transparent background.
	Background string `json:"background"`
	// TileColor and TileVariation are the settings of the mosaic and regions
	// tiles. The default preset holds the usual tiles, which are dark gray. A
	// preset sets its own if these do not suit its background, for example
	// because the background is light, and the other presets leave them empty.
	TileColor     string  `json:"tileColor,omitempty"`
	TileVariation float64 `json:"tileVariation,omitempty"`
}

// sharedColorPresets lists the palettes that every generator page offers after
// its default palette. Add or change a palette here to change the menu of
// every page.
var sharedColorPresets = []colorPreset{
	{Name: "neon", Label: "Neon (cyan and pink)", Base: "#2bd9e6", Accent: "#ff3fb4", Grid: "#1b4f55", Background: "#0b0b16"},
	{Name: "synthwave", Label: "Synthwave (violet and pink)", Base: "#b967ff", Accent: "#ff6ad5", Grid: "#3a1f5c", Background: "#120824"},
	{Name: "downtown", Label: "Downtown (mint and yellow)", Base: "#7cf7c4", Accent: "#f7e65c", Grid: "#2a5546", Background: "#0b0b16"},
	{Name: "sprawl", Label: "Sprawl (periwinkle and orange)", Base: "#8fa8ff", Accent: "#ff6a3d", Grid: "#33406b", Background: "#0b0b16"},
	{Name: "ember", Label: "Ember (amber and sky blue)", Base: "#ffb347", Accent: "#39d0ff", Grid: "#5a4120", Background: "#0b0b16"},
	{Name: "forest", Label: "Forest (green and lime)", Base: "#76e39a", Accent: "#e8f06b", Grid: "#234a31", Background: "#07140d"},
	{Name: "industrial", Label: "Industrial (orange and violet)", Base: "#ff8a3d", Accent: "#c64bff", Grid: "#5a3218", Background: "#0b0b16"},
	{Name: "mono", Label: "Monochrome (gray and white)", Base: "#9aa3ad", Accent: "#ffffff", Grid: "#2e3338", Background: "#111315"},
	{Name: "blueprint", Label: "Blueprint (white on blue)", Base: "#dfe9ff", Accent: "#ffffff", Grid: "#2a4f8f", Background: "#0e2a5c"},
	{Name: "paper", Label: "Paper (navy and red on cream)", Base: "#16213f", Accent: "#cf2f1f", Grid: "#cfc6b0", Background: "#f2ead8", TileColor: "#ece3cf", TileVariation: 0.08},
	{Name: "print", Label: "Print (teal and orange on cream)", Base: "#0a4a52", Accent: "#d63f17", Grid: "#d6ccb4", Background: "#f5eedf", TileColor: "#ece3cf", TileVariation: 0.08},
	// These three have the colors of a circuit board: white silkscreen, gold
	// contacts, and copper that shows through the solder mask.
	{Name: "board-black", Label: "Black board (white and gold)", Base: "#ecece6", Accent: "#dcab52", Grid: "#322d2d", Background: "#141417", TileColor: "#231f20", TileVariation: 0.08},
	{Name: "board-blue", Label: "Blue board (white and gold)", Base: "#f0f0ec", Accent: "#e0b056", Grid: "#2058b8", Background: "#0c2a78", TileColor: "#143f94", TileVariation: 0.08},
	{Name: "board-green", Label: "Green board (white and gold)", Base: "#eef0ea", Accent: "#e0b056", Grid: "#1f7a48", Background: "#06452b", TileColor: "#0f5c37", TileVariation: 0.08},
}

// pageColorPresets returns the preset menu of one generator page. The menu
// starts with a preset named "default" that holds the colors of defaults,
// which the caller takes from the generator's DefaultOptions, and it continues
// with sharedColorPresets. pageColorPresets ignores the name and label of
// defaults, uses the base color if the grid color is empty, and treats the
// backgrounds "none" and "transparent" as a transparent background.
func pageColorPresets(defaults colorPreset) []colorPreset {
	normalize := func(color string) string {
		return strings.ToLower(strings.TrimSpace(color))
	}
	background := normalize(defaults.Background)
	if background == "none" || background == "transparent" {
		background = ""
	}
	first := colorPreset{
		Name:       "default",
		Label:      "Default colors",
		Base:       normalize(defaults.Base),
		Accent:     normalize(defaults.Accent),
		Grid:       normalize(cmp.Or(strings.TrimSpace(defaults.Grid), defaults.Base)),
		Background: background,
		TileColor:  genopts.DefaultTileColor, TileVariation: genopts.DefaultTileVariation,
	}
	return append([]colorPreset{first}, sharedColorPresets...)
}

// numberField is the argument of the numberField and rangeField templates.
type numberField struct {
	// Name is the field of the request, and ID is the id of the input.
	Name, ID string
	// MaxName and MaxID belong to the second number of a range.
	MaxName, MaxID string
	Label          string
	// Limits holds the attributes with the minimum, the maximum, and the step.
	Limits template.HTMLAttr
}

// newNumberField returns the argument of the numberField template. The pages call
// it as number. A limit that is "" does not exist. sliderMax is optional. It is the
// right end of the slider, for a number whose useful values are far below its
// maximum. The user can still type a larger number.
func newNumberField(name, label string, min, max any, step float64, sliderMax ...float64) numberField {
	limits := ""
	if min != "" {
		limits += fmt.Sprintf(` min="%v"`, min)
	}
	if max != "" {
		limits += fmt.Sprintf(` max="%v"`, max)
	}
	limits += fmt.Sprintf(` step="%v"`, step)
	if len(sliderMax) > 0 {
		limits += fmt.Sprintf(` data-slider-max="%v"`, sliderMax[0])
	}
	return numberField{Name: name, ID: inputID(name), Label: label, Limits: template.HTMLAttr(limits)}
}

// newRangeField returns the argument of the rangeField template. The pages call it
// as range2.
func newRangeField(name, maxName, label string, min, max any, step float64, sliderMax ...float64) numberField {
	field := newNumberField(name, label, min, max, step, sliderMax...)
	field.MaxName, field.MaxID = maxName, inputID(maxName)
	return field
}

// inputID returns the id of the input for a field of a request: the name with a
// small first letter, or the whole name for a field inside a field, such as
// "Light.Edges".
func inputID(name string) string {
	if strings.Contains(name, ".") {
		return name
	}
	return strings.ToLower(name[:1]) + name[1:]
}

// without returns the argument of the latticeFields template: the parts whose
// settings the page leaves out, because its generator never draws them.
func without(parts ...string) map[string]bool {
	omitted := map[string]bool{}
	for _, part := range parts {
		omitted[part] = true
	}
	return omitted
}

// newPageTemplate parses a page together with the shared templates that the
// page includes. The template in page.html holds the style that every page
// shares, the templates in presets.html render the color preset menu and send
// the presets to the page's script, the templates in nav.html render the
// navigation bar, the template in layout.html holds the markup that the
// generator pages share, and the templates in fields.html render the form
// fields of the options in the genopts package. The pages' scripts are in web/static, and
// handleStatic serves them.
//
// newPageTemplate parses the page last, so that the page can define a shared
// template again to replace it.
func newPageTemplate(name, page string) *template.Template {
	t := template.New(name).Funcs(template.FuncMap{"number": newNumberField, "range2": newRangeField, "without": without})
	for _, shared := range []struct{ name, text string }{
		{"pageStyle", pageStyleHTML},
		{"colorPresets", colorPresetsHTML},
		{"generatorNav", generatorNavHTML},
		{"sharedFields", sharedFieldsHTML},
		{"generatorLayout", generatorLayoutHTML},
	} {
		template.Must(t.New(shared.name).Parse(shared.text))
	}
	return template.Must(t.Parse(page))
}
