package console

import (
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
)

// labelNames holds names for the kinds of instruments. The names at index
// kindCount suit any kind.
var labelNames = [kindCount + 1][]string{
	buttons:   {"IGNITION", "OVERRIDE", "EJECT", "PURGE", "ARM", "ABORT"},
	keypad:    {"ACCESS", "AUTH", "CODES", "INPUT", "LOCKOUT", "CIPHER"},
	lamps:     {"STATUS", "ALARMS", "INTERLOCK", "DOORS", "FAULTS"},
	meter:     {"COOLANT", "CORE TEMP", "PRESSURE", "O2", "OUTPUT", "RESERVES", "LOAD", "NOISE"},
	bars:      {"FUEL", "BATTERY", "SHIELDS", "HULL", "BANDWIDTH", "MEMORY"},
	sliders:   {"TRIM", "GAIN", "THRUST", "FLOW", "BALANCE", "MIX"},
	scope:     {"SIGNAL", "CARRIER", "PULSE", "BIO", "TREMOR", "FREQ", "PHASE"},
	radar:     {"PROXIMITY", "SONAR", "CONTACTS", "TRACKING", "SWEEP"},
	diagram:   {"NETWORK", "LIFE SUPPORT", "POWER GRID", "PIPES", "UPLINK"},
	textLog:   {"EVENTS", "ORDERS", "TRAFFIC", "COMMS", "BOOT", "ERRORS"},
	vent:      {"EXHAUST", "INTAKE", "SCRUBBER"},
	patch:     {"BUS A", "BUS B", "RELAY", "TRUNK"},
	kindCount: {"NAV", "AUX", "CRYO", "MED", "CARGO", "AIRLOCK", "DECK 4", "PUMP 2", "SECTOR 7", "BACKUP", "REACTOR", "MAINT"},
}

// labelHeight returns the number of rows that a label needs.
func labelHeight(o Options) int {
	return max(2, int(math.Ceil((o.LabelFontSize/72+0.03)/(o.Pitch*sqrt3/2))))
}

// reserveLabel leaves rows for a label at the upper edge of p if p is large enough.
// The label starts at the dot that labelDot returns.
func reserveLabel(p *panel, o Options) {
	rows := labelHeight(o)
	if o.Labels && !p.unpowered && !p.hexagonal() && p.rows() >= max(15, rows+13) {
		p.labelRows = rows
	}
}

func labelDot(p *panel) pos {
	r := p.top + (p.labelRows+2)/2
	from, _ := p.span(r, 0)
	return cell(from+6, r)
}

// namer gives each panel a different name.
type namer struct {
	names [kindCount + 1][]string
}

func newNamer(rng *rand.Rand) *namer {
	n := &namer{}
	for k, names := range labelNames {
		names = slices.Clone(names)
		rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
		n.names[k] = names
	}
	return n
}

// name returns an unused name for an instrument, or an empty string if there is
// none that fits in the given number of characters.
func (n *namer) name(k kind, characters int) string {
	for _, k := range []kind{k, kindCount} {
		for i, name := range n.names[k] {
			if len(name) <= characters {
				n.names[k] = slices.Delete(n.names[k], i, i+1)
				return name
			}
		}
	}
	return ""
}

// labelRoom returns the number of characters that fit beside the dot of p.
func labelRoom(p *panel, o Options) int {
	dot := labelDot(p)
	_, to := p.span(dot.R, 2)
	// A character of a monospaced font is about 0.6 times as wide as its size.
	return int((float64(to-xOf(dot))*o.Pitch/2 - 0.1) / (0.62 * o.LabelFontSize / 72))
}

// drawLabel adds the label of p with its dot.
func (d *drawing) drawLabel(p *panel, o Options) {
	layer, dot := layerFor(p, false), labelDot(p)
	d.mark(layer, dot, filled, 0.45, d.light.of(p, d.light.Lamps))
	d.layers[layer].Labels = append(d.layers[layer].Labels, hexgrid.GridLabelRequest{
		Component:  dot,
		Candidates: []hexgrid.GridLabelCandidate{{Text: p.label, SideOrder: []int{0}}},
		Gap:        0.3 * o.Pitch,
		Padding:    0.005,
		ObjectGap:  0.005,
	})
}
