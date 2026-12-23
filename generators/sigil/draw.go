package sigil

import (
	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/latticepath"
)

// layer holds the components and traces that share one color.
type layer struct {
	components []hexgrid.GridComponent
	traces     []hexgrid.GridTrace
	// placed records the positions that hold a component of this layer,
	// whether the layer draws it or holds it as a hidden anchor.
	placed map[hexgrid.GridPosition]bool
}

// addComponent adds c to l unless l already has a component at its position.
// If hidden is true, l holds the component only as a hidden anchor for its
// traces, and another layer draws it.
func (l *layer) addComponent(c component, hidden bool) {
	if l.placed[c.position] {
		return
	}
	l.placed[c.position] = true
	l.components = append(l.components, hexgrid.GridComponent{
		Position:    c.position,
		Style:       style(c.radius),
		RadiusScale: c.radius,
		Hidden:      hidden,
	})
}

// The layers of a drawing, from the bottom to the top.
const (
	baseLevel = iota
	accentLevel
	breachLevel
)

// drawing is a sigil before rendering.
type drawing struct {
	// Base holds the traces and components in the base color, and Accent
	// holds the accented traces, their components, and the accented center.
	// Breach holds the breach routes and the components on them.
	Base   layer
	Accent layer
	Breach layer
	// Regions holds the regions that the background tiles show, if any.
	Regions []hexgrid.Region
	// Facts holds what a frame tells about the design.
	Facts []hexgrid.FrameField
}

// level returns the layer of a connection.
func (c connection) level() int {
	switch {
	case c.breach:
		return breachLevel
	case c.accent:
		return accentLevel
	default:
		return baseLevel
	}
}

// draw converts the components and connections of b into components and
// traces. A connection ends at the component at its last position, unless it is
// open, in which case it ends at a terminal pad. The drawing omits the dropped
// groups and the components that corruption removed.
//
// Each component is drawn only in the highest layer that uses it: the breach
// layer if a breach reaches it, the accent layer if an accent trace reaches it
// or if it is the accented center, and the base layer otherwise. A lower layer
// whose traces reach the component holds it as a hidden anchor, so that the
// glows of two layers never overlap on one component.
func (b *builder) draw() drawing {
	d := drawing{
		Base:   layer{placed: make(map[hexgrid.GridPosition]bool)},
		Accent: layer{placed: make(map[hexgrid.GridPosition]bool)},
		Breach: layer{placed: make(map[hexgrid.GridPosition]bool)},
	}
	layers := [...]*layer{baseLevel: &d.Base, accentLevel: &d.Accent, breachLevel: &d.Breach}

	// live lists the components that the drawing shows, and at finds them by
	// position.
	var live []component
	at := make(map[hexgrid.GridPosition]component)
	// top maps each component's position to the highest layer that uses it.
	top := make(map[hexgrid.GridPosition]int)
	for i, c := range b.components {
		if b.dropped[c.group] || b.removed[i] {
			continue
		}
		live = append(live, c)
		at[c.position] = c
		top[c.position] = baseLevel
	}
	center := hexgrid.GridPosition{}
	_, hasCenter := at[center]
	if hasCenter && b.o.AccentCenter {
		top[center] = accentLevel
	}
	for _, c := range b.connections {
		top[c.path[0]] = max(top[c.path[0]], c.level())
		if end := c.path[len(c.path)-1]; !c.open {
			top[end] = max(top[end], c.level())
		}
	}

	// The base layer holds every component, so that the components that no
	// trace reaches still appear.
	for _, c := range live {
		d.Base.addComponent(c, top[c.position] != baseLevel)
	}
	if hasCenter && b.o.AccentCenter {
		d.Accent.addComponent(at[center], top[center] != accentLevel)
	}
	for _, c := range b.connections {
		level := c.level()
		l := layers[level]
		ends := []hexgrid.GridPosition{c.path[0]}
		if !c.open {
			ends = append(ends, c.path[len(c.path)-1])
		}
		for _, p := range ends {
			l.addComponent(at[p], top[p] != level)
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
