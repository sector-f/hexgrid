package virus

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
)

// heat classifies an infection by how recent it is. Without Options.Heat,
// every infection is warm.
type heat int

const (
	cold heat = iota
	warm
	hot
)

const (
	// hotAge and warmAge are the largest ages of a hot and of a warm
	// infection, as fractions of Options.Steps.
	hotAge  = 0.15
	warmAge = 0.5
	// hotGlowBlur and hotGlowOpacity scale the accent glow for hot
	// infections. Cold infections do not glow.
	hotGlowBlur    = 1.6
	hotGlowOpacity = 1.9
)

// Gaps, padding, and clearances of the labels, in inches.
const (
	labelGap       = 0.025
	labelPadding   = 0.01
	labelObjectGap = 0.015
)

// drawing collects the layers of the image. The network layer draws every
// device and the links that the virus has not used. Each heat has a wires
// layer and a marks layer. A wires layer draws the links that the virus has
// used, and it holds hidden copies of the infected devices, so that its traces
// stop at the devices' outer walls. A marks layer draws the overlays inside
// the infected devices.
type drawing struct {
	n        *network
	o        Options
	ob       outbreak
	infected []bool

	network      hexgrid.Layer
	wires, marks [3]hexgrid.Layer
}

func draw(n *network, o Options, ob outbreak) *drawing {
	d := &drawing{n: n, o: o, ob: ob, infected: ob.infected(o.Steps)}
	d.network = hexgrid.Layer{
		Name:           "network",
		Color:          o.BaseColor,
		GlowEnabled:    o.BaseGlow,
		GlowBlurRadius: o.BaseGlowBlurRadius,
		GlowOpacity:    o.BaseGlowOpacity,
		GlowStyle:      o.BaseGlowStyle,
	}
	hotColor, warmColor, coldColor := heatColors(o.AccentColor)
	styles := [3]struct {
		name, color   string
		glow          bool
		blur, opacity float64
	}{
		cold: {"cold", coldColor, false, 0, 0},
		warm: {"warm", warmColor, o.AccentGlow, o.AccentGlowBlurRadius, o.AccentGlowOpacity},
		hot:  {"hot", hotColor, o.AccentGlow, hotGlowBlur * o.AccentGlowBlurRadius, min(1, hotGlowOpacity*o.AccentGlowOpacity)},
	}
	for h, style := range styles {
		layer := hexgrid.Layer{Color: style.color, GlowEnabled: style.glow, GlowStyle: o.AccentGlowStyle}
		if style.glow {
			layer.GlowBlurRadius, layer.GlowOpacity = style.blur, style.opacity
		}
		d.wires[h], d.marks[h] = layer, layer
		d.wires[h].Name = style.name + "-wires"
		d.marks[h].Name = style.name + "-marks"
	}

	for i := range n.devices {
		d.network.Components = append(d.network.Components, d.component(i))
	}
	d.drawLinks()
	d.drawInfections()
	if strings.TrimSpace(o.OriginLabel) != "" {
		d.labelOrigin()
	}
	if o.SubnetLabels {
		d.labelSubnets()
	}
	if o.HostLabels {
		d.labelHosts()
	}
	return d
}

func (d *drawing) component(i int) hexgrid.GridComponent {
	dev := d.n.devices[i]
	return hexgrid.GridComponent{Position: dev.position, Style: kinds[dev.kind].style, RadiusScale: kinds[dev.kind].scale}
}

// heatOf returns the heat of an infection that is age steps old.
func (d *drawing) heatOf(age int) heat {
	switch {
	case !d.o.Heat:
		return warm
	case float64(age) <= hotAge*float64(d.o.Steps):
		return hot
	case float64(age) <= warmAge*float64(d.o.Steps):
		return warm
	default:
		return cold
	}
}

// drawLinks draws each link that the virus has used in the wires layer of
// its heat, and every other link in the network layer. It also draws the
// packet stubs.
func (d *drawing) drawLinks() {
	spread := d.ob.spreadThrough(d.n, d.infected)
	for l, link := range d.n.links {
		capacity := min(lineCapacity(d.o, d.n.devices[link.a].kind), lineCapacity(d.o, d.n.devices[link.b].kind))
		if child := d.ob.child(d.n, l, d.infected); child >= 0 {
			lines := link.lines
			if d.o.FlowLines {
				lines = flowLines(spread[child])
			}
			h := d.heatOf(d.o.Steps - d.ob.time[child])
			d.wires[h].Traces = append(d.wires[h].Traces, wire(link.cells, min(lines, capacity), true))
			continue
		}
		d.network.Traces = append(d.network.Traces, wire(link.cells, min(link.lines, capacity), true))
		if d.o.Packets && d.infected[link.a] != d.infected[link.b] {
			d.drawPacket(l)
		}
	}
}

// drawPacket draws a stub that leaves the infected end of link l beside the
// link and covers the part of the link that the payload has crossed. The stub
// ends in a terminal pad, which marks the payload, at a free cell, so that
// the renderer bundles the stub beside the link. A component at the tip would
// keep the renderer from bundling the stub with the link, and the editor adds
// a hidden copy of every component to every layer.
func (d *drawing) drawPacket(l int) {
	link := d.n.links[l]
	from, cells, delay := link.a, link.cells, d.ob.delay[l][0]
	if d.infected[link.b] {
		from, cells, delay = link.b, reversed(link.cells), d.ob.delay[l][1]
	}
	// The stub shares the side of its device with the link.
	if lineCapacity(d.o, d.n.devices[from].kind) < link.lines+1 {
		return
	}
	// The stub must leave the outline of its device. After the stub ends,
	// the link moves back to the center of its lane, at a turn or with a
	// short jog, so the stub must leave the link room for that before the
	// device at its far end.
	first := 1
	for float64(first)*d.o.Pitch*sqrt3/2 < d.n.outline(d.n.devices[from].kind)+d.n.clearance {
		first++
	}
	to := link.b
	if from == link.b {
		to = link.a
	}
	room := int(math.Ceil((d.n.outline(d.n.devices[to].kind)+d.n.clearance)/d.o.Pitch)) + 2
	progress := float64(d.o.Steps-d.ob.time[from]) / float64(delay)
	tip := stubTip(cells, progress, first, room)
	if tip < 0 {
		return
	}
	h := d.heatOf(0)
	d.wires[h].Traces = append(d.wires[h].Traces, wire(cells[:tip+1], 1, false))
}

// stubTip returns the index of the cell where a packet stub ends. The stub
// covers about the fraction progress of cells, and it ends at a free cell
// that lies at least first cells along the link and that is not a turn of the
// link. Between the tip and the last cell, the link must turn, or it must run
// straight for at least room cells. stubTip returns -1 if no such cell
// exists.
func stubTip(cells []cell, progress float64, first, room int) int {
	steps := len(cells) - 1
	turnsAfter := func(tip int) bool {
		for i := tip + 1; i < steps-1; i++ {
			if isTurn(cells, i) {
				return true
			}
		}
		return false
	}
	k := min(max(int(math.Round(progress*float64(steps))), first), steps-1)
	for _, candidate := range []int{k, k - 1, k + 1} {
		if candidate < first || candidate > steps-1 || isTurn(cells, candidate) {
			continue
		}
		if turnsAfter(candidate) || steps-candidate >= room {
			return candidate
		}
	}
	return -1
}

// drawInfections draws an overlay inside each infected device. Patient zero
// is filled and always hot, because it keeps sending out the virus.
func (d *drawing) drawInfections() {
	for i := range d.n.devices {
		if !d.infected[i] {
			continue
		}
		age := d.o.Steps - d.ob.time[i]
		h := d.heatOf(age)
		style, fraction := hexgrid.ComponentStyleDouble, 0.6
		switch {
		case i == d.ob.patientZero:
			style, fraction = hexgrid.ComponentStyleFilled, 1
			if d.o.Heat {
				h = hot
			}
		case d.o.AgeRings:
			style, fraction = ageMark(age, d.o.Steps)
		}
		// Every wires layer gets a hidden copy, because a link of one heat
		// can start at a device of another heat.
		hidden := d.component(i)
		hidden.Hidden = true
		for w := range d.wires {
			d.wires[w].Components = append(d.wires[w].Components, hidden)
		}
		overlay := d.component(i)
		if isIoT(d.n.devices[i].kind) {
			// A small device has no room for an outline inside it.
			style, fraction = hexgrid.ComponentStyleFilled, 1
		}
		overlay.Style = style
		overlay.RadiusScale *= fraction
		d.marks[h].Components = append(d.marks[h].Components, overlay)
	}
}

// ageMark returns the overlay of a device that has been infected for age of
// the given number of steps. Older infections get larger overlays with more
// rings.
func ageMark(age, steps int) (hexgrid.ComponentStyle, float64) {
	f := 1.0
	if steps > 0 {
		f = float64(age) / float64(steps)
	}
	switch {
	case f < 0.2:
		return hexgrid.ComponentStyleFilled, 0.28
	case f < 0.45:
		return hexgrid.ComponentStyleSingle, 0.45
	case f < 0.7:
		return hexgrid.ComponentStyleDouble, 0.65
	default:
		return hexgrid.ComponentStyleTriple, 0.82
	}
}

// flowLines returns the number of traces of a link through which the virus
// infected the given number of devices.
func flowLines(count int) int {
	switch {
	case count >= 20:
		return 3
	case count >= 5:
		return 2
	default:
		return 1
	}
}

// labelOrigin labels patient zero with Options.OriginLabel. The renderer
// places the labels in the order of their requests, so the origin label comes
// first and wins over the subnet labels and the host labels.
func (d *drawing) labelOrigin() {
	d.network.Labels = append(d.network.Labels, label(d.n.devices[d.ob.patientZero].position, d.o.OriginLabel))
}

// labelSubnets labels the core with the whole address range, each router
// with the range that it routes, and each firewall with its subnet's own
// /24. assignAddresses derives these ranges from the backbone. The routers
// come before the firewalls, so their labels win where both do not fit. A
// router that is also its subnet's firewall gets only the router's label,
// because the range that it routes holds the subnet's /24.
func (d *drawing) labelSubnets() {
	d.network.Labels = append(d.network.Labels, label(d.n.devices[coreDevice].position, "10.0.0.0/8", "10/8"))
	for _, sub := range d.n.subnets {
		if sub.router >= 0 && sub.block.IsValid() {
			long, short := rangeLabels(sub.block)
			d.network.Labels = append(d.network.Labels, label(d.n.devices[sub.router].position, long, short))
		}
	}
	for _, sub := range d.n.subnets {
		if sub.firewall >= 0 && sub.firewall != sub.router && sub.lan.IsValid() {
			long, short := rangeLabels(sub.lan)
			d.network.Labels = append(d.network.Labels, label(d.n.devices[sub.firewall].position, long, short))
		}
	}
}

// labelHosts names the switches and the databases after their subnet's own
// /24. In 10.5.2.0/24, the hub is SW-5.2, and the access switches and the
// databases are SW-5.2.1, DB-5.2.1, and so on. labelHosts leaves the devices
// of a subnet without an address range unlabeled. The renderer places these
// labels after the subnet labels, so the subnet labels win where both do not
// fit.
func (d *drawing) labelHosts() {
	switches := make([]int, len(d.n.subnets))
	databases := make([]int, len(d.n.subnets))
	for i, dev := range d.n.devices {
		if dev.subnet == outside {
			continue
		}
		prefix, ok := d.n.hostPrefix(dev.subnet)
		if !ok {
			continue
		}
		var text string
		switch dev.kind {
		case distribution:
			text = "SW-" + prefix
		case access:
			switches[dev.subnet]++
			text = fmt.Sprintf("SW-%s.%d", prefix, switches[dev.subnet])
		case database:
			databases[dev.subnet]++
			text = fmt.Sprintf("DB-%s.%d", prefix, databases[dev.subnet])
		default:
			continue
		}
		d.network.Labels = append(d.network.Labels, label(d.n.devices[i].position, text))
	}
}

// label requests a label at p. The renderer tries the texts in order and
// places the first one that fits, or none if no text fits.
func label(p cell, texts ...string) hexgrid.GridLabelRequest {
	var candidates []hexgrid.GridLabelCandidate
	for _, text := range texts {
		candidates = append(candidates, hexgrid.GridLabelCandidate{Text: text})
	}
	return hexgrid.GridLabelRequest{
		Component:  p,
		Candidates: candidates,
		Gap:        labelGap,
		Padding:    labelPadding,
		ObjectGap:  labelObjectGap,
	}
}

// scene returns the scene that draws the image, with metadata stored in it.
// A wires layer without traces holds only hidden anchors, so scene leaves it
// out, and it also leaves out every empty layer.
func (d *drawing) scene(metadata string) hexgrid.Scene {
	layers := []hexgrid.Layer{d.network}
	for h := range d.wires {
		if len(d.wires[h].Traces) > 0 {
			layers = append(layers, d.wires[h])
		}
		layers = append(layers, d.marks[h])
	}
	layers = slices.DeleteFunc(layers, func(l hexgrid.Layer) bool {
		return len(l.Components) == 0 && len(l.Traces) == 0
	})
	scene := hexgrid.Scene{Options: renderOptions(d.o), Layers: layers, Metadata: metadata}
	if d.o.ShowsRegions() {
		scene.Regions = d.regions()
	}
	return scene
}

// wire returns a trace along cells. If toComponent is true, the trace hides
// its terminal and ends at the outline of the component at its last cell.
// Otherwise it ends in a terminal pad.
func wire(cells []cell, lines int, toComponent bool) hexgrid.GridTrace {
	var path []cell
	for i := 1; i < len(cells)-1; i++ {
		if isTurn(cells, i) {
			path = append(path, cells[i])
		}
	}
	path = append(path, cells[len(cells)-1])
	return hexgrid.GridTrace{Start: cells[0], Path: path, Lines: lines, HideTerminal: toComponent}
}

// isTurn reports whether the path of cells changes direction at index i.
func isTurn(cells []cell, i int) bool {
	return cells[i].Sub(cells[i-1]) != cells[i+1].Sub(cells[i])
}

func reversed(cells []cell) []cell {
	r := slices.Clone(cells)
	slices.Reverse(r)
	return r
}

// renderOptions returns the hexgrid options that draw an image with the
// settings of o.
func renderOptions(o Options) hexgrid.Options {
	r := hexgrid.DefaultOptions()
	r.Width = o.Width
	r.Height = o.Height
	r.Orientation = o.Orientation
	r.Color = o.BaseColor
	r.GridColor = o.GridColor
	r.Background = o.Background
	r.Outline = o.Outline()
	r.Grid.Pitch = o.Pitch
	r.Grid.Radius = o.GridRadius(o.Pitch)
	r.Tiles = o.Tiles(o.Pitch, o.Seed)
	r.Grid.StrokeWidth = 0
	if o.ShowBackgroundGrid {
		r.Grid.StrokeWidth = o.GridStrokeWidth
	}
	// Every radius scale in this package is a fraction of the pitch.
	r.ComponentRadius = o.Pitch
	r.ComponentStrokeWidth = o.ComponentStrokeWidth
	r.ComponentMiddleHexagonScale = o.ComponentMiddleHexagonScale
	r.ComponentInnerHexagonScale = o.ComponentInnerHexagonScale
	r.TraceStrokeWidth = o.TraceStrokeWidth
	r.TraceSpacing = o.TraceSpacing
	r.NodeRadius = o.NodeRadius
	r.TerminalStyle = o.TerminalStyle
	r.LabelFontFamily = o.LabelFont
	r.LabelFontSize = o.LabelFontSize
	return r
}
