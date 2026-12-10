package sigil

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// layer holds the components and traces that share one color.
type layer struct {
	components []hexgrid.GridComponent
	traces     []hexgrid.GridTrace
	// placed records the positions that hold a component of this layer.
	placed map[hexgrid.GridPosition]bool
}

// addComponent adds c to l unless l already has a component at its position.
func (l *layer) addComponent(c component) {
	if l.placed[c.position] {
		return
	}
	l.placed[c.position] = true
	l.components = append(l.components, hexgrid.GridComponent{Position: c.position, Style: style(c.radius), RadiusScale: c.radius})
}

// drawing is a sigil before rendering.
type drawing struct {
	// Base holds the traces and components in the base color, and Accent
	// holds the accented traces, their components, and the accented center.
	// Breach holds the breach routes and the components on them.
	Base   layer
	Accent layer
	Breach layer
}

// draw converts the components and connections of b into components and
// traces. A connection ends at the component at its last position, unless it is
// open, in which case it ends at a terminal pad. The drawing omits the dropped
// groups and the components that corruption removed.
func (b *builder) draw() drawing {
	d := drawing{
		Base:   layer{placed: make(map[hexgrid.GridPosition]bool)},
		Accent: layer{placed: make(map[hexgrid.GridPosition]bool)},
		Breach: layer{placed: make(map[hexgrid.GridPosition]bool)},
	}
	at := make(map[hexgrid.GridPosition]component)
	for i, c := range b.components {
		if b.dropped[c.group] || b.removed[i] {
			continue
		}
		at[c.position] = c
		d.Base.addComponent(c)
	}
	center, hasCenter := at[hexgrid.GridPosition{}]
	if hasCenter && b.o.AccentCenter {
		d.Accent.addComponent(center)
	}

	for _, c := range b.connections {
		l := &d.Base
		switch {
		case c.breach:
			l = &d.Breach
		case c.accent:
			l = &d.Accent
		}
		l.addComponent(at[c.path[0]])
		if !c.open {
			l.addComponent(at[c.path[len(c.path)-1]])
		}
		l.traces = append(l.traces, hexgrid.GridTrace{
			Start:        c.path[0],
			Path:         latticepath.CompressPath(c.path),
			Lines:        c.lines,
			HideTerminal: !c.open,
		})
	}
	return d
}
