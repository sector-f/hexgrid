package servecmd

import "github.com/sector-f/hexgrid/screen"

// screenLook is a named set of settings for the screen view.
type screenLook struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	// Hint describes the look.
	Hint   string         `json:"hint"`
	Screen screen.Options `json:"screen"`
}

// screenLooks lists the looks that the Screen group offers. The first one is the
// default. A look keeps the pattern number of the page, and it does not change the
// brightness of the parts or of the background, because those belong to the design.
var screenLooks = func() []screenLook {
	look := func(name, label, hint string, change func(*screen.Options)) screenLook {
		o := defaultViewOptions().Screen
		change(&o)
		return screenLook{Name: name, Label: label, Hint: hint, Screen: o}
	}
	return []screenLook{
		look("monitor", "Monitor", "Shows a lit screen behind slightly dirty glass", func(o *screen.Options) {}),
		look("clean", "Clean", "Shows only the glow and leaves out the effects of the glass and the camera", func(o *screen.Options) {
			o.Uneven, o.Ambient, o.Reflection, o.Grime, o.Grain = 0, 0, 0, 0, 0
		}),
		look("crt", "Old CRT", "Adds strong scan lines, a soft focus, and separated colors", func(o *screen.Options) {
			o.ScanLines, o.ScanLinePitch, o.Aberration, o.Blur = 0.9, 0.04, 0.018, 0.007
			o.Exposure, o.Glow, o.Spill, o.Uneven, o.Grain = 1.3, 1.7, 0.7, 1.4, 1.5
		}),
		look("dirty", "Dirty glass", "Adds smudges, dust, and the reflections of a bright room", func(o *screen.Options) {
			o.Grime, o.Ambient, o.Reflection, o.ReflectionDistance = 2, 7, 3, 0.14
		}),
		look("overdrive", "Overdrive", "Makes the picture much brighter and adds a stronger glow", func(o *screen.Options) {
			o.Exposure, o.Glow, o.Spill, o.Lines = 1.8, 2, 0.85, 1.6
			o.Aberration = 0.006
		}),
		look("dying", "Dying tube", "Makes the picture dim, blurry, and uneven", func(o *screen.Options) {
			o.Exposure, o.Glow, o.Blur, o.Aberration = 0.55, 1, 0.012, 0.03
			o.ScanLines, o.Uneven, o.Grain = 0.8, 2, 4
		}),
	}
}()
