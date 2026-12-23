package console

import (
	"cmp"
	"math"
	"math/rand"
	"slices"

	"github.com/sector-f/hexgrid"
)

// kind is a kind of instrument.
type kind int

const (
	buttons kind = iota
	keypad
	lamps
	meter
	bars
	sliders
	scope
	radar
	diagram
	textLog
	vent
	patch
	kindCount
)

const (
	single = hexgrid.ComponentStyleSingle
	double = hexgrid.ComponentStyleDouble
	triple = hexgrid.ComponentStyleTriple
	filled = hexgrid.ComponentStyleFilled
)

// smallest holds the smallest number of rows, and of cells per row, of a panel
// that suits each kind.
var smallest = [kindCount]struct{ rows, cells int }{
	buttons: {8, 10},
	keypad:  {8, 10},
	lamps:   {8, 12},
	meter:   {13, 13},
	bars:    {11, 13},
	sliders: {8, 14},
	scope:   {13, 16},
	radar:   {24, 26},
	diagram: {22, 26},
	textLog: {11, 13},
	vent:    {8, 10},
	patch:   {13, 18},
}

// ventLimit is the largest number of rows of a panel that suits a vent. A larger
// vent would look dull.
const ventLimit = 26

func (k kind) suits(rows, cells int) bool {
	return rows >= smallest[k].rows && cells >= smallest[k].cells && (k != vent || rows <= ventLimit)
}

// chooser spreads the kinds of instruments over the panels according to their
// weights.
type chooser struct {
	weights [kindCount]int
	used    [kindCount]int
}

// candidates returns the kinds that a panel of the given size can hold, the most
// suitable one first. It leaves out the kinds for which skip returns true.
func (c *chooser) candidates(rows, cells int, rng *rand.Rand, skip func(kind) bool) []kind {
	var kinds []kind
	var rank [kindCount]float64
	for k := range kindCount {
		if c.weights[k] > 0 && k.suits(rows, cells) && !skip(k) {
			kinds = append(kinds, k)
			// The kinds that are the farthest behind their share come first.
			rank[k] = (float64(c.used[k]) + 0.2 + 0.6*rng.Float64()) / float64(c.weights[k])
		}
	}
	slices.SortStableFunc(kinds, func(a, b kind) int { return cmp.Compare(rank[a], rank[b]) })
	return kinds
}

// instrument draws the contents of one panel.
type instrument struct {
	*sketch
	p   *panel
	rng *rand.Rand
	// top and bottom are the rows of the frame, without the rows of the label, and
	// rows is the distance between them. cells is the width of the panel in the
	// middle row middle.
	top, bottom, rows, cells int
	middle                   pos
}

func newInstrument(p *panel, rng *rand.Rand) *instrument {
	top, bottom := p.inner()
	middle := p.middle()
	from, to := p.span(middle.R, 0)
	return &instrument{sketch: newSketch(func(q pos) bool { return p.has(q, 1) }), p: p, rng: rng, top: top, bottom: bottom, rows: bottom - top, cells: (to - from) / 2, middle: middle}
}

// contents is a finished instrument.
type contents struct {
	*sketch
	kind kind
}

func (c contents) mirrored() contents { return contents{c.sketch.mirrored(), c.kind} }

// fillPanel draws an instrument in p. preset is the
// kind that the panel must show if possible, or -1.
func fillPanel(p *panel, c *chooser, preset kind, rng *rand.Rand, skip func(kind) bool) contents {
	size := newInstrument(p, rng)
	kinds := c.candidates(size.rows, size.cells, rng, skip)
	if preset >= 0 {
		kinds = slices.Insert(kinds, 0, preset)
	}
	// Any of the last kinds fits every panel.
	for _, k := range append(kinds, lamps, vent) {
		in := newInstrument(p, rng)
		in.draw(k)
		// An instrument that leaves most of its panel empty is not suitable.
		// The module of a rack shows the instrument of its row in any case.
		parts := len(in.marks) + len(in.lines)
		if k == preset && (parts >= 3 || p.row != 0 && parts > 0) || parts >= 3 && len(in.cover)*14 >= in.rows*in.cells {
			return contents{in.sketch, k}
		}
	}
	return contents{newInstrument(p, rng).sketch, vent}
}

func (in *instrument) draw(k kind) {
	switch k {
	case buttons:
		in.drawButtons()
	case keypad:
		in.drawKeypad()
	case lamps:
		in.drawLamps()
	case meter:
		in.drawMeter()
	case bars:
		in.drawBars()
	case sliders:
		in.drawSliders()
	case scope:
		in.drawScope()
	case radar:
		in.drawRadar()
	case diagram:
		in.drawDiagram()
	case textLog:
		in.drawLog()
	case vent:
		in.drawVent()
	case patch:
		in.drawPatchBay(nil)
	}
}

// oneIn reports true once in n times on average.
func (in *instrument) oneIn(n int) bool { return in.rng.Intn(n) == 0 }

// spanIn returns the first and the last x at which the panel has a cell in row r
// at a distance of margin cells from the frame.
func (in *instrument) spanIn(r, margin int) (from, to int) {
	from, to = in.p.span(r, margin)
	return from + (from^r)&1, to - (to^r)&1
}

// segment draws a straight bundle in row r.
func (in *instrument) segment(other bool, from, to, r, lines int) {
	if to > from {
		in.line(other, straight(cell(from, r), cell(to, r)), lines)
	}
}

// grid returns the largest regular grid of positions that fits in the panel, with
// spacing cells between neighbors and margin cells to the frame.
func (in *instrument) grid(spacing, margin int) []pos {
	var best []pos
	for offset := range spacing * spacing {
		var cells []pos
		for r := in.top; r <= in.bottom; r++ {
			from, to := in.spanIn(r, margin)
			for x := from; x <= to; x += 2 {
				q := cell(x, r)
				if mod(q.Q, spacing) == offset%spacing && mod(q.R, spacing) == offset/spacing && in.p.has(q, margin) {
					cells = append(cells, q)
				}
			}
		}
		if len(cells) > len(best) {
			best = cells
		}
	}
	return best
}

func mod(a, n int) int { return (a%n + n) % n }

// drawButtons draws a row of large buttons. Tall panels surround each button with
// a ring of traces.
func (in *instrument) drawButtons() {
	room := in.rows/2 - 2
	radius := min(room, in.cells/2-3, 10)
	size := min(4.2, float64(room)*0.78)
	pitch := 2*room + 1
	ring := radius >= 6
	if ring {
		size = min(4.2, float64(radius)*0.52)
		pitch = 2*radius + 4
	}
	// The panel is narrower than its middle row at its upper or lower edge.
	narrow := min(in.p.widthAt(in.top), in.p.widthAt(in.bottom), 2*in.cells) / 2
	most := 40
	if ring {
		most = 7
	}
	count := max(1, min(most, (max(narrow, in.cells-in.rows/2)-2)/pitch))
	for i := range count {
		q := step(in.middle, east, (2*i-count+1)*pitch/2)
		other := count > 1 && in.oneIn(3)
		if !in.p.has(q, 2) {
			continue
		}
		style := triple
		if !ring && in.oneIn(3) {
			style = []hexgrid.ComponentStyle{double, filled}[in.rng.Intn(2)]
		}
		in.mark(other, q, style, max(1, size))
		if ring {
			in.ring(!other, q, radius, 2)
		}
	}
}

// ring draws a hexagon of traces around a center.
func (in *instrument) ring(other bool, center pos, radius, lines int) {
	for d := range 6 {
		in.mark(other, step(center, d, radius), single, bundleEnd)
	}
	for d := range 6 {
		in.line(other, straight(step(center, d, radius), step(center, d+1, radius)), lines)
	}
}

// drawKeypad draws a honeycomb of keys, some of which are lit.
func (in *instrument) drawKeypad() {
	for _, q := range in.grid(3, 2) {
		style, other := single, false
		switch in.rng.Intn(9) {
		case 0, 1:
			style = filled
		case 2:
			style, other = filled, true
		case 3:
			style = double
		}
		in.mark(other, q, style, 1.25)
	}
}

// drawLamps draws a few large lamps, as large as the panel allows.
func (in *instrument) drawLamps() {
	var cells []pos
	radius := max(1, min(4, in.rows/2-2))
	for ; radius >= 1; radius-- {
		if cells = in.grid(2*radius+2, radius+1); len(cells) > 1 || radius == 1 {
			break
		}
	}
	for _, q := range cells {
		in.mark(in.oneIn(3), q, []hexgrid.ComponentStyle{triple, double, filled}[in.rng.Intn(3)], 0.86*float64(max(1, radius))+0.2)
	}
}

// drawMeter draws columns of dots, which are filled up to a level that changes
// from column to column.
func (in *instrument) drawMeter() {
	phase, speed, ripple := 6*in.rng.Float64(), 0.2+0.25*in.rng.Float64(), 0.7+0.5*in.rng.Float64()
	first, last := min(in.p.leftAt(in.top), in.p.leftAt(in.bottom)), max(in.p.rightAt(in.top), in.p.rightAt(in.bottom))
	first += (first ^ in.bottom ^ 1) & 1
	height := float64((in.rows - 5) / 2)
	for i, x := 0, first; x <= last; i, x = i+1, x+4 {
		level := 0.5 + 0.3*math.Sin(phase+speed*float64(i)) + 0.2*math.Sin(phase+ripple*float64(i))
		var column []pos
		for r := in.bottom - 3; r >= in.top+3; r -= 2 {
			if q := cell(x, r); in.p.has(q, 2) {
				column = append(column, q)
			}
		}
		if len(column) < 2 {
			continue
		}
		for _, q := range column {
			switch y := float64(in.bottom-3-q.R) / 2 / height; {
			case y <= level:
				in.mark(y > 0.74, q, filled, 0.8)
			default:
				in.mark(false, q, single, 0.42)
			}
		}
	}
}

// drawBars draws horizontal bars of different lengths.
func (in *instrument) drawBars() {
	value := 0.3 + 0.5*in.rng.Float64()
	for r := in.top + 3; r <= in.bottom-3; r += 3 {
		from, to := in.spanIn(r, 3)
		if to-from < 10 {
			continue
		}
		value = min(0.98, max(0.2, value+0.6*(in.rng.Float64()-0.5)))
		end := from + max(8, int(value*float64(to-from)))
		end -= (end ^ r) & 1
		other := value > 0.85
		in.mark(other, cell(from, r), single, 0.7)
		in.mark(other, cell(end, r), filled, 0.9)
		in.segment(other, from, end, r, 3)
	}
}

// drawSliders draws knobs on horizontal rails.
func (in *instrument) drawSliders() {
	spacing := 5
	count := max(1, (in.rows-2)/spacing)
	for i := range count {
		r := in.top + (in.rows-spacing*(count-1))/2 + spacing*i
		from, to := in.spanIn(r, 3)
		if to-from < 12 {
			continue
		}
		knob := from + 6 + in.rng.Intn(to-from-11)
		knob -= (knob ^ r) & 1
		other := in.oneIn(4)
		in.mark(other, cell(from, r), single, 0.5)
		in.mark(other, cell(to, r), single, 0.5)
		in.mark(other, cell(knob, r), []hexgrid.ComponentStyle{filled, double}[in.rng.Intn(2)], 1.6)
		in.segment(other, from, knob, r, 1)
		in.segment(other, knob, to, r, 1)
	}
}

// drawVent draws horizontal slots.
func (in *instrument) drawVent() {
	for r := in.top + 3; r <= in.bottom-3; r += 2 {
		from, to := in.spanIn(r, 3)
		in.segment(false, from, to, r, 1)
	}
}

// drawLog draws lines of text, whose words are dashes.
func (in *instrument) drawLog() {
	for r := in.top + 3; r <= in.bottom-3; r += 2 {
		if in.rows > 18 && in.oneIn(7) {
			continue
		}
		from, to := in.spanIn(r, 3)
		end := from + int((0.45+0.55*in.rng.Float64())*float64(to-from))
		other := in.oneIn(9)
		for x := from; x+4 <= end; {
			length := min(4+2*in.rng.Intn(8), (end-x)/2*2)
			in.segment(other, x, x+length, r, 1)
			x += length + 4
		}
	}
}

// drawScope draws line graphs above tick marks.
func (in *instrument) drawScope() {
	count := max(1, in.rows/15)
	if in.p.main {
		count = max(2, in.rows/18)
	}
	for i := range count {
		base := in.top + in.rows*(2*i+1)/(2*count)
		height := max(2, in.rows/(2*count)-3)
		var ok bool
		if height, ok = in.graph(base-1, height, i%2 == 1, 2+min(1, count/3)); !ok {
			continue
		}
		r := base + height + 1
		from, to := in.spanIn(r, 3)
		for x := from; x <= to; x += 6 {
			if q := cell(x, r); in.p.has(q, 2) {
				in.mark(false, q, single, 0.32)
			}
		}
	}
}

// graph draws a line graph from left to right around the row base. It returns the
// largest distance between the graph and the row, which is height or less. It reports
// false if there is no room for a graph.
func (in *instrument) graph(base, height int, other bool, lines int) (int, bool) {
	from, to := in.spanIn(base, 4)
	// Several peaks must fit side by side.
	height = max(2, min(height, (to-from)/8))
	for _, r := range []int{base - height, base + height} {
		a, b := in.p.span(r, 3)
		from, to = max(from, a), min(to, b)
	}
	from += (from ^ base) & 1
	at := cell(from, base)
	path := []pos{at}
	advance := func(direction, n int) {
		for range n {
			next := step(at, direction, 1)
			if xOf(next) > to {
				return
			}
			at = next
			path = append(path, at)
		}
	}
	heartbeat := in.rng.Intn(2) == 0
	for xOf(at) < to-2 {
		if heartbeat {
			up := max(2, height*(5+in.rng.Intn(6))/10)
			down := height * (2 + in.rng.Intn(5)) / 10
			if xOf(at)+2*up+2*down+4 > to {
				advance(east, to)
				break
			}
			advance(northeast, up)
			advance(southeast, up+down)
			advance(northeast, down)
			advance(east, 3+in.rng.Intn(9))
			continue
		}
		if target := base - height + in.rng.Intn(2*height+1); target < at.R {
			advance(northeast, at.R-target)
		} else {
			advance(southeast, target-at.R)
		}
		advance(east, 1+in.rng.Intn(3))
	}
	if len(path) < 6 {
		return height, false
	}
	in.mark(other, path[0], filled, 0.8)
	in.mark(other, path[len(path)-1], filled, 0.8)
	return height, in.line(other, path, lines)
}

// drawRadar draws rings around a center, a beam with a trail, and a few targets.
func (in *instrument) drawRadar() {
	const rings = 4
	spacing := min(in.rows/2-2, in.cells/2-3) / rings
	if spacing < 2 {
		return
	}
	radius := rings * spacing
	center := in.middle
	in.mark(false, center, triple, min(1.6, 0.55*float64(spacing)))
	for i := 1; i <= rings; i++ {
		lines := 1
		if i == rings {
			lines = 3
		}
		in.ring(false, center, i*spacing, lines)
	}
	beam := in.rng.Intn(6)
	for i := range rings {
		in.line(true, straight(step(center, beam, i*spacing), step(center, beam, (i+1)*spacing)), 3)
	}
	// The trail thins out behind the beam. Its lines run parallel to the rings.
	for a := 3; a < radius; a++ {
		if a%spacing == 0 {
			continue
		}
		length := []int{a - 1, a * 3 / 10, a * 6 / 10, a * 3 / 10}[a%4]
		if length < 2 {
			continue
		}
		from := step(step(center, beam, a), beam+2, 1)
		in.line(true, straight(from, step(from, beam+2, length-1)), 1)
	}
	for range 14 {
		sector, a := beam+2+in.rng.Intn(4), 2+in.rng.Intn(radius-2)
		along := 1 + in.rng.Intn(a-1)
		q := step(step(center, sector, a-along), sector+1, along)
		size := 1.2
		if spacing < 4 {
			size = 0.7
		}
		in.mark(in.rng.Intn(2) == 0, q, []hexgrid.ComponentStyle{filled, double, filled}[in.rng.Intn(3)], size)
	}
	// Lines of text fill the space beside the rings.
	for r := in.top + 3; r <= in.bottom-3; r += 2 {
		from, to := in.spanIn(r, 3)
		away := max(r-center.R, center.R-r)
		half := 2*radius - away + 8
		if away > radius || in.p.hexagonal() {
			continue
		}
		for _, s := range [2][2]int{{from, xOf(center) - half}, {xOf(center) + half, to}} {
			if s[1]-s[0] < 10 || in.oneIn(6) {
				continue
			}
			length := 2 * (3 + in.rng.Intn(min(20, (s[1]-s[0])/2-2)))
			if s[0] == from {
				in.segment(in.oneIn(8), from, from+length, r, 1)
			} else {
				in.segment(in.oneIn(8), to-length, to, r, 1)
			}
		}
	}
}

// drawDiagram draws a network of components, part of which has failed.
func (in *instrument) drawDiagram() {
	type node struct {
		at   pos
		size float64
	}
	var nodes []node
	spacing := 8
	if in.p.main {
		spacing = 11
	}
	for range 900 {
		r := in.top + 3 + in.rng.Intn(max(1, in.rows-5))
		from, to := in.spanIn(r, 3)
		if to <= from {
			continue
		}
		q := cell(from+in.rng.Intn(to-from+1), r)
		if !in.p.has(q, 4) || slices.ContainsFunc(nodes, func(n node) bool { return n.at.DistanceTo(q) < spacing }) {
			continue
		}
		nodes = append(nodes, node{q, []float64{0.9, 1.1, 1.5, 2.6}[in.rng.Intn(4)]})
	}
	if len(nodes) < 3 {
		return
	}
	// The part of the network near one component has the other color.
	source, far := nodes[in.rng.Intn(len(nodes))].at, 0
	for _, n := range nodes {
		far = max(far, n.at.DistanceTo(source))
	}
	failed := func(n node) bool { return n.at.DistanceTo(source) < far*2/5 }
	for _, n := range nodes {
		style := triple
		if n.size < 1.2 {
			style = []hexgrid.ComponentStyle{single, filled, double}[in.rng.Intn(3)]
		}
		in.mark(failed(n), n.at, style, n.size)
	}

	type pair struct{ a, b, distance int }
	var pairs []pair
	for i := range nodes {
		for j := range i {
			pairs = append(pairs, pair{i, j, nodes[i].at.DistanceTo(nodes[j].at)})
		}
	}
	slices.SortStableFunc(pairs, func(a, b pair) int { return cmp.Compare(a.distance, b.distance) })
	group := make([]int, len(nodes))
	for i := range group {
		group[i] = i
	}
	for _, c := range pairs {
		// A few connections close loops.
		if group[c.a] == group[c.b] && (c.distance > 2*spacing || in.rng.Intn(4) > 0) {
			continue
		}
		path := in.route(nodes[c.a].at, nodes[c.b].at, 80, 2, c.a, c.b)
		if path == nil || !in.line(failed(nodes[c.a]) && failed(nodes[c.b]), path, 1+in.rng.Intn(3)) {
			continue
		}
		from, to := group[c.a], group[c.b]
		for i, g := range group {
			if g == from {
				group[i] = to
			}
		}
	}
}

// route finds a path to a position inside the panel, at least margin cells from the
// frame. It avoids all parts except the components with the given indices.
func (in *instrument) route(from, to pos, limit, margin int, through ...int) []pos {
	goal := in.p.board.index(to)
	return in.routeToAny(from, func(at int) bool { return at == goal }, limit, margin, through...)
}

// routeToAny is like route, but it finds the closest cell for which goal returns
// true. goal gets the index of a cell on the board.
func (in *instrument) routeToAny(from pos, goal func(at int) bool, limit, margin int, through ...int) []pos {
	path, _ := in.p.board.route(from, goal, pathCost{step: 1, turn: 3, limit: limit, extra: func(at int) int {
		q := in.p.board.position(at)
		if part, ok := in.cover[q]; !in.p.has(q, margin) || ok && (part == trace || !slices.Contains(through, part)) {
			return -1
		}
		return 0
	}})
	return path
}

// litSocket is the size of a socket that holds a cord. A larger one would touch the
// cords in the next row of the grid.
const litSocket = 0.62

// drawPatchBay draws rows of sockets that cords join. Each feed holds the ends of
// the traces of a ribbon, which lie on the frame of the panel. Each of these traces
// continues to a socket, and the cords join sockets of different ribbons. Spare
// cords keep a large bay from looking empty.
func (in *instrument) drawPatchBay(feeds [][]pos) {
	var sockets []pos
	// socketAt maps the position of each socket to its index, which is also the
	// index of its component.
	socketAt := make(map[pos]int)
	for i, r := 0, in.top+3; r <= in.bottom-3; i, r = i+1, r+4 {
		from, to := in.spanIn(r, 3)
		for x := from + 4*(i%2); x <= to; x += 8 {
			if q := cell(x, r); in.p.has(q, 2) && in.mark(false, q, single, litSocket) {
				socketAt[q] = len(sockets)
				sockets = append(sockets, q)
			}
		}
	}
	// feedOf holds the feed of each socket plus one.
	feedOf := make([]int, len(sockets))
	for i, feed := range feeds {
		for _, from := range feed {
			path := in.routeToAny(from, func(at int) bool { s, ok := socketAt[in.p.board.position(at)]; return ok && feedOf[s] == 0 }, 60, 1)
			if path == nil || !in.line(false, path, 1) {
				continue
			}
			s := socketAt[path[len(path)-1]]
			feedOf[s] = i + 1
			in.marks[s].style = filled
		}
	}
	joined := make([]bool, len(sockets))
	join := func(a, b, limit int) bool {
		path := in.route(sockets[a], sockets[b], limit, 2, a, b)
		other := in.rng.Intn(5) < 2
		if path == nil || !in.line(other, path, 2) {
			return false
		}
		for _, s := range []int{a, b} {
			joined[s] = true
			in.marks[s].style, in.marks[s].other = filled, other
		}
		return true
	}
	var fed, spare []int
	for s, feed := range feedOf {
		if feed != 0 {
			fed = append(fed, s)
		} else {
			spare = append(spare, s)
		}
	}
	in.rng.Shuffle(len(fed), func(i, j int) { fed[i], fed[j] = fed[j], fed[i] })
	for _, a := range fed {
		if joined[a] {
			continue
		}
		// A cord that crosses the bay looks better than a short one.
		ends := slices.DeleteFunc(slices.Clone(fed), func(b int) bool { return feedOf[b] == feedOf[a] || joined[b] })
		slices.SortStableFunc(ends, func(b, c int) int {
			return cmp.Compare(sockets[c].DistanceTo(sockets[a]), sockets[b].DistanceTo(sockets[a]))
		})
		for _, b := range ends {
			if join(a, b, 130) {
				break
			}
		}
	}
	busy := len(fed)
	for range 80 {
		if len(spare) < 2 || busy*100 > len(sockets)*60 {
			break
		}
		a, b := spare[in.rng.Intn(len(spare))], spare[in.rng.Intn(len(spare))]
		if a == b || joined[a] || joined[b] || sockets[a].DistanceTo(sockets[b]) < 6 || !join(a, b, 70) {
			continue
		}
		busy += 2
	}
	for s := range sockets {
		if !joined[s] {
			in.marks[s].size = bundleEnd
		}
	}
}
