package geometry

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	svgo "github.com/ajstarks/svgo"
)

// These are the values of Frame.Style.
const (
	// FrameStyleSchematic draws a border with grid references and a title block
	// below the design, like a technical drawing.
	FrameStyleSchematic = "schematic"
	// FrameStyleHUD draws corner brackets around the design, with a line of
	// text above it and two lines below it.
	FrameStyleHUD = "hud"
)

// FrameRole selects where a frame shows a field.
type FrameRole string

// These are the roles of the fields of a frame. A frame shows at most one field
// of each of the first three roles.
const (
	FrameRoleTitle    FrameRole = "title"
	FrameRoleSubtitle FrameRole = "subtitle"
	FrameRoleSeed     FrameRole = "seed"
	// FrameRoleFact marks a field that describes the design, and
	// FrameRoleDetail marks a field that describes the drawing.
	FrameRoleFact   FrameRole = "fact"
	FrameRoleDetail FrameRole = "detail"
)

// MaxFrameFacts is the largest number of facts that a frame has room for.
const MaxFrameFacts = 8

// FrameField is one text of a frame.
type FrameField struct {
	Role FrameRole
	// Name is the caption of the field. The frame does not draw the names of
	// the title and the subtitle.
	Name string
	// Text is the text that the frame shows. If it is empty, the frame leaves
	// the field out.
	Text string
	// Automatic is the text that the field has unless the user replaces it.
	// The renderer does not use it.
	Automatic string
}

// Frame is a border with text around the design. Its zero value is no frame. A
// frame does not change the design. The renderer draws the design smaller, in
// the part of the canvas that Placement returns, and it draws the frame around
// it. The size of a frame's lines and text depends only on the shorter side of
// the canvas.
type Frame struct {
	Style string
	// Color is the color of the lines and of most of the text, and AccentColor
	// is the color of the rest.
	Color, AccentColor string
	Fields             []FrameField
	// Code is the number that the block of small hexagons in the corner of the
	// frame encodes.
	Code uint64
}

// frameUnits is the length of the shorter side of the canvas in frame units.
// Every length below that has no other unit is in frame units, so that a frame
// has the same proportions at every size.
const frameUnits = 18

const (
	// frameMargin is the distance between the edge of the canvas and the frame,
	// and frameBand is the width of the band that holds the grid references.
	frameMargin = 0.4
	frameBand   = 0.4
	// frameInset is the distance between the border of a schematic and the
	// design.
	frameInset = 0.2
	// The title block is lower on a wide canvas, where its facts fit in two
	// columns.
	titleBlockHeight     = 2.2
	wideTitleBlockHeight = 1.5
	wideFrame            = 1.2
	// hudTop and hudBottom are the heights above and below the design that the
	// text and the brackets of a HUD use.
	hudTop    = 1.2
	hudBottom = 1.75
	// bracketGap is the distance between the design and the brackets.
	bracketGap = 0.2

	// monospaceAdvance is the width of a character of a monospaced font as a
	// fraction of the font size. The common ones have an advance of 0.6 to
	// 0.602.
	monospaceAdvance = 0.602
	frameFontFamily  = "monospace"

	frameClipPathID = "frame-design-clip"
)

// frameUnit returns the length of a frame unit in inches.
func frameUnit(width, height float64) float64 { return min(width, height) / frameUnits }

// isWide reports whether a canvas is wide enough for the low title block. It
// accepts any unit of length.
func isWide(width, height float64) bool { return width >= wideFrame*height }

// titleBlock returns the height of the title block in frame units.
func titleBlock(width, height float64) float64 {
	if isWide(width, height) {
		return wideTitleBlockHeight
	}
	return titleBlockHeight
}

// Placement returns where a canvas of the given size, in inches, shows the
// design: the top left corner of the design, and its scale. Without a frame, the
// design fills the canvas.
func (f Frame) Placement(width, height float64) (x, y, scale float64) {
	u := frameUnit(width, height)
	var left, top, right, bottom float64
	switch f.Style {
	case FrameStyleSchematic:
		left = (frameMargin + frameBand + frameInset) * u
		top, right, bottom = left, left, left+titleBlock(width, height)*u
	case FrameStyleHUD:
		left, right = frameMargin*u, frameMargin*u
		top, bottom = hudTop*u, hudBottom*u
	default:
		return 0, 0, 1
	}
	roomX, roomY := width-left-right, height-top-bottom
	scale = min(roomX/width, roomY/height)
	return left + (roomX-width*scale)/2, top + (roomY-height*scale)/2, scale
}

// shown returns the fields of a role that the frame shows.
func (f Frame) shown(role FrameRole) []FrameField {
	var fields []FrameField
	for _, field := range f.Fields {
		if field.Role == role && field.Text != "" {
			fields = append(fields, field)
		}
	}
	return fields
}

func (f Frame) text(role FrameRole) string {
	if fields := f.shown(role); len(fields) > 0 {
		return fields[0].Text
	}
	return ""
}

// framePen draws lines and text whose coordinates and sizes are in frame units.
type framePen struct {
	canvas *svgo.SVG
	// unit is the length of a frame unit in SVG user units.
	unit float64
}

func (p framePen) length(v float64) string {
	return strconv.FormatFloat(math.Round(v*p.unit*100)/100, 'f', -1, 64)
}

func (p framePen) line(x1, y1, x2, y2, width float64, color string) {
	fmt.Fprintf(p.canvas.Writer, "<path d=\"M%s %sL%s %s\" stroke=\"%s\" stroke-width=\"%s\"/>\n",
		p.length(x1), p.length(y1), p.length(x2), p.length(y2), html.EscapeString(color), p.length(width))
}

func (p framePen) rect(x, y, width, height, stroke float64, color string) {
	fmt.Fprintf(p.canvas.Writer, "<rect x=\"%s\" y=\"%s\" width=\"%s\" height=\"%s\" stroke=\"%s\" stroke-width=\"%s\"/>\n",
		p.length(x), p.length(y), p.length(width), p.length(height), html.EscapeString(color), p.length(stroke))
}

// frameText is one piece of text. If the text is wider than room, the pen draws
// it smaller. A room of zero does not limit it.
type frameText struct {
	text    string
	size    float64
	color   string
	anchor  string
	bold    bool
	spacing float64
	room    float64
}

// width returns the width of the text at its full size.
func (t frameText) width() float64 {
	return float64(utf8.RuneCountInString(t.text)) * (t.size*monospaceAdvance + t.spacing)
}

func (p framePen) text(x, y float64, t frameText) {
	if t.text == "" {
		return
	}
	if width := t.width(); t.room > 0 && width > t.room {
		// The baseline moves up with the size, so that the text stays in the
		// middle of its line.
		shrink := t.room / width
		y -= t.size * (1 - shrink) * 0.35
		t.size *= shrink
		t.spacing *= shrink
	}
	anchor, weight := t.anchor, "500"
	if anchor == "" {
		anchor = "start"
	}
	if t.bold {
		weight = "700"
	}
	spacing := ""
	if t.spacing != 0 {
		spacing = fmt.Sprintf(` letter-spacing="%s"`, p.length(t.spacing))
	}
	fmt.Fprintf(p.canvas.Writer, "<text x=\"%s\" y=\"%s\" font-size=\"%s\" font-weight=\"%s\" text-anchor=\"%s\"%s fill=\"%s\" stroke=\"none\">%s</text>\n",
		p.length(x), p.length(y), p.length(t.size), weight, anchor, spacing, html.EscapeString(t.color), html.EscapeString(t.text))
}

// drawFrame draws the frame of the scene around the design.
func drawFrame(canvas *svgo.SVG, scene Scene) {
	f := scene.Frame
	u := frameUnit(scene.Width, scene.Height)
	pen := framePen{canvas: canvas, unit: u * unitsPerInch}
	x, y, scale := f.Placement(scene.Width, scene.Height)
	design := Rect{MinX: x / u, MinY: y / u, MaxX: (x + scene.Width*scale) / u, MaxY: (y + scene.Height*scale) / u}
	width, height := scene.Width/u, scene.Height/u

	canvas.Group(`id="frame"`, `fill="none"`, fmt.Sprintf(`font-family="%s"`, frameFontFamily))
	if f.Style == FrameStyleSchematic {
		f.drawSchematic(pen, width, height, design)
	} else {
		f.drawHUD(pen, width, height, design)
	}
	canvas.Gend()
}

// drawSchematic draws the border, the grid references, and the title block of a
// schematic. The canvas measures width by height frame units, and design holds
// the bounds of the design.
func (f Frame) drawSchematic(p framePen, width, height float64, design Rect) {
	const thin, thick = 0.03, 0.06
	left, top := frameMargin+frameBand, frameMargin+frameBand
	right, bottom := width-left, height-top
	p.rect(frameMargin, frameMargin, width-2*frameMargin, height-2*frameMargin, thin, f.Color)
	p.rect(left, top, right-left, bottom-top, thick, f.Color)

	// The references divide the sides into parts of similar length: numbers
	// across, and letters down.
	reference := frameText{size: 0.26, color: f.Color, anchor: "middle"}
	columns := min(max(int(math.Round((right-left)/2.7)), 1), 26)
	for i := range columns {
		step := (right - left) / float64(columns)
		reference.text = strconv.Itoa(i + 1)
		center := left + step*(float64(i)+0.5)
		p.text(center, frameMargin+0.29, reference)
		p.text(center, height-frameMargin-0.11, reference)
		if i > 0 {
			at := left + step*float64(i)
			p.line(at, frameMargin, at, top, thin, f.Color)
			p.line(at, bottom, at, height-frameMargin, thin, f.Color)
		}
	}
	rows := min(max(int(math.Round((bottom-top)/2.8)), 1), 26)
	for i := range rows {
		step := (bottom - top) / float64(rows)
		reference.text = string(rune('A' + i))
		center := top + step*(float64(i)+0.5) + 0.09
		p.text(frameMargin+frameBand/2, center, reference)
		p.text(width-frameMargin-frameBand/2, center, reference)
		if i > 0 {
			at := top + step*float64(i)
			p.line(frameMargin, at, left, at, thin, f.Color)
			p.line(right, at, width-frameMargin, at, thin, f.Color)
		}
	}

	f.drawRulers(p, left, right, design)
	f.drawTitleBlock(p, left, right, bottom-titleBlock(width, height), bottom, isWide(width, height))
}

// drawRulers fills the strips between the design and the sides of the border
// with a ruler, if the design is narrower than the border. The marks are one
// fortieth of the height of the design apart, and every fourth one is longer.
func (f Frame) drawRulers(p framePen, left, right float64, design Rect) {
	if design.MinX-left < 0.5 {
		return
	}
	const thin = 0.02
	const parts = 40
	for _, side := range []struct{ x, direction float64 }{{design.MinX - 0.12, -1}, {design.MaxX + 0.12, 1}} {
		p.line(side.x, design.MinY, side.x, design.MaxY, thin, f.Color)
		for i := range parts + 1 {
			length := 0.1
			if i%4 == 0 {
				length = 0.24
			}
			y := design.MinY + (design.MaxY-design.MinY)*float64(i)/parts
			p.line(side.x, y, side.x+side.direction*length, y, thin, f.Color)
		}
	}
}

// drawTitleBlock draws the title block of a schematic: the facts on the left,
// the title and the details in the middle, and the code on the right. A wide
// title block has two columns of facts.
func (f Frame) drawTitleBlock(p framePen, left, right, top, bottom float64, wide bool) {
	const thin, thick = 0.03, 0.06
	height := bottom - top
	p.line(left, top, right, top, thick, f.Color)

	codeLeft := right - height
	p.line(codeLeft, top, codeLeft, bottom, thin, f.Color)
	f.drawCode(p, codeLeft+height/2, top+height/2, 0.42*height)

	middle := left
	if facts := f.shown(FrameRoleFact); len(facts) > 0 {
		columns, columnWidth := 1, 5.4
		if wide {
			columns, columnWidth = 2, 4.4
		}
		if len(facts) == 1 {
			columns = 1
		}
		rows := (len(facts) + columns - 1) / columns
		step := min(height/(float64(rows)+0.5), 0.5)
		for i, fact := range facts {
			x := left + columnWidth*float64(i/rows)
			row := i % rows
			y := top + (height-step*float64(rows))/2 + step*(float64(row)+0.5)
			size := min(0.25, 0.62*step)
			name := frameText{text: fact.Name, size: size, color: f.Color, spacing: 0.02, room: 0.55 * columnWidth}
			gap := min(name.width(), name.room) + 0.6
			text := frameText{text: fact.Text, size: size, color: f.Color, anchor: "end", bold: true, room: columnWidth - gap}
			p.text(x+0.25, y+0.35*size, name)
			p.text(x+columnWidth-0.25, y+0.35*size, text)
			if row < rows-1 && i < len(facts)-1 {
				p.line(x+0.25, y+step/2, x+columnWidth-0.25, y+step/2, 0.012, f.Color)
			}
		}
		for i := range columns {
			middle += columnWidth
			p.line(middle, top, middle, bottom, []float64{thin, 0.012}[(columns-1-i)%2], f.Color)
		}
	}

	details := append(f.shown(FrameRoleSeed), f.shown(FrameRoleDetail)...)
	cellHeight := 0.0
	if len(details) > 0 {
		cellHeight = 0.33 * height
		f.drawDetails(p, details, middle, codeLeft, bottom-cellHeight, bottom)
	}
	upper := height - cellHeight
	title := frameText{text: f.text(FrameRoleTitle), size: 0.6 * upper, color: f.Color, bold: true, spacing: 0.04 * upper, room: codeLeft - middle - 0.6}
	subtitle := frameText{text: f.text(FrameRoleSubtitle), size: 0.2 * upper, color: f.AccentColor, bold: true, spacing: 0.035 * upper, room: title.room}
	switch {
	case subtitle.text == "":
		p.text(middle+0.3, top+0.7*upper, title)
	case title.text == "":
		p.text(middle+0.3, top+0.57*upper, subtitle)
	default:
		p.text(middle+0.3, top+0.58*upper, title)
		p.text(middle+0.3, top+0.87*upper, subtitle)
	}
}

// drawDetails draws a row of cells that each hold the name and the text of one
// field. The width of a cell depends on the length of its text.
func (f Frame) drawDetails(p framePen, details []FrameField, left, right, top, bottom float64) {
	height := bottom - top
	nameSize, textSize := 0.24*height, 0.4*height
	p.line(left, top, right, top, 0.03, f.Color)
	widths := make([]float64, len(details))
	total := 0.0
	for i, field := range details {
		name := frameText{text: field.Name, size: nameSize}
		text := frameText{text: field.Text, size: textSize}
		widths[i] = max(name.width(), text.width()) + 0.4
		total += widths[i]
	}
	x := left
	for i, field := range details {
		width := widths[i] * (right - left) / total
		p.text(x+0.14, top+0.34*height, frameText{text: field.Name, size: nameSize, color: f.Color, room: width - 0.24})
		p.text(x+0.14, top+0.83*height, frameText{text: field.Text, size: textSize, color: f.Color, bold: true, room: width - 0.24})
		x += width
		if i < len(details)-1 {
			p.line(x, top, x, bottom, 0.03, f.Color)
		}
	}
}

// drawHUD draws the brackets and the text of a HUD. The arguments are those of
// drawSchematic.
func (f Frame) drawHUD(p framePen, width, height float64, design Rect) {
	left, top := design.MinX-bracketGap, design.MinY-bracketGap
	right, bottom := design.MaxX+bracketGap, design.MaxY+bracketGap
	arm := min(1.6, (right-left)/4, (bottom-top)/4)
	corner := func(x, y, dx, dy float64) {
		fmt.Fprintf(p.canvas.Writer, "<path d=\"M%s %sH%sV%s\" stroke=\"%s\" stroke-width=\"%s\"/>\n",
			p.length(x+dx*arm), p.length(y), p.length(x), p.length(y+dy*arm), html.EscapeString(f.AccentColor), p.length(0.11))
	}
	corner(left, top, 1, 1)
	corner(right, top, -1, 1)
	corner(left, bottom, 1, -1)
	corner(right, bottom, -1, -1)

	// The marks between the brackets divide each side into parts of about one
	// frame unit.
	marks := func(from, to float64, draw func(at, length float64)) {
		parts := max(int(math.Round((to-from)/1.0)), 1)
		for i := 1; i < parts; i++ {
			at := from + (to-from)*float64(i)/float64(parts)
			if at-from < arm+0.4 || to-at < arm+0.4 {
				continue
			}
			length := 0.14
			if (i-parts/2)%4 == 0 {
				length = 0.3
			}
			draw(at, length)
		}
	}
	marks(top, bottom, func(at, length float64) {
		p.line(left, at, left-length, at, 0.04, f.Color)
		p.line(right, at, right+length, at, 0.04, f.Color)
	})

	seed := frameText{size: 0.28, color: f.AccentColor, anchor: "end", bold: true, spacing: 0.02}
	if fields := f.shown(FrameRoleSeed); len(fields) > 0 {
		seed.text = fields[0].Name + " " + fields[0].Text
	}
	var heading []string
	for _, role := range []FrameRole{FrameRoleTitle, FrameRoleSubtitle} {
		if text := f.text(role); text != "" {
			heading = append(heading, text)
		}
	}
	line := top - 0.28
	seed.room = 0.5 * (right - left)
	p.text(right, line, seed)
	p.text(left, line, frameText{text: strings.Join(heading, " // "), size: 0.3, color: f.Color, bold: true, spacing: 0.03,
		room: right - left - min(seed.width(), seed.room) - 0.4})

	const codeRadius = 0.52
	f.drawCode(p, right-codeRadius, bottom+0.28+codeRadius, codeRadius)
	join := func(role FrameRole) string {
		var parts []string
		for _, field := range f.shown(role) {
			parts = append(parts, field.Name+" "+field.Text)
		}
		return strings.Join(parts, " / ")
	}
	room := right - left - 2*codeRadius - 0.4
	facts, details := join(FrameRoleFact), join(FrameRoleDetail)
	if facts == "" {
		facts, details = details, ""
	}
	p.text(left, bottom+0.62, frameText{text: facts, size: 0.27, color: f.Color, bold: true, room: room})
	p.text(left, bottom+1.08, frameText{text: details, size: 0.22, color: f.Color, room: room})
}

const (
	// codeRings is the number of rings around the center of the code.
	codeRings = 5
	// The code has 91 cells. Its corners mark its orientation, 64 cells hold
	// the number, and the other 21 hold a checksum.
	codeCheckBits = 21
)

// codeCells returns the axial positions of the cells of the code that hold its
// bits, row by row, and the positions of its corners.
func codeCells() (cells, corners [][2]int) {
	for r := -codeRings; r <= codeRings; r++ {
		for q := -codeRings; q <= codeRings; q++ {
			if s := q + r; s < -codeRings || s > codeRings {
				continue
			}
			zeros := 0
			for _, v := range []int{q, r, q + r} {
				if v == 0 {
					zeros++
				}
			}
			if zeros == 1 && max(abs(q), abs(r), abs(q+r)) == codeRings {
				corners = append(corners, [2]int{q, r})
				continue
			}
			cells = append(cells, [2]int{q, r})
		}
	}
	return cells, corners
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// codeBits returns the bits of the code of a number, in the order of the cells
// that codeCells returns. The first 64 bits are the number, mixed by a function
// that can be inverted, so that similar numbers have different codes.
func codeBits(number uint64) []bool {
	mixed := mixCode(number + 0x9e3779b97f4a7c15)
	check := mixCode(mixed ^ 0xa5a5a5a5a5a5a5a5)
	bits := make([]bool, 0, 64+codeCheckBits)
	for i := range 64 {
		bits = append(bits, mixed>>i&1 == 1)
	}
	for i := range codeCheckBits {
		bits = append(bits, check>>i&1 == 1)
	}
	return bits
}

// mixCode is the output function of the SplitMix64 generator.
func mixCode(v uint64) uint64 {
	v = (v ^ v>>30) * 0xbf58476d1ce4e5b9
	v = (v ^ v>>27) * 0x94d049bb133111eb
	return v ^ v>>31
}

// drawCode draws the code as a block of small hexagons with the given center and
// half width. A large hexagon is a one, and a small one is a zero. The corners
// have the accent color, and one of them is hollow.
func (f Frame) drawCode(p framePen, x, y, radius float64) {
	size := radius / (codeRings + 0.5) / sqrt3
	hexagon := func(cell [2]int, scale float64) string {
		center := Point{X: x + size*sqrt3*(float64(cell[0])+float64(cell[1])/2), Y: y + size*1.5*float64(cell[1])}
		var path strings.Builder
		for i, v := range HexVertices(center.X, center.Y, size*scale, "pointy") {
			command := "L"
			if i == 0 {
				command = "M"
			}
			path.WriteString(command + p.length(v.X) + " " + p.length(v.Y))
		}
		return path.String() + "Z"
	}
	cells, corners := codeCells()
	bits := codeBits(f.Code)
	var data, marks strings.Builder
	for i, cell := range cells {
		if bits[i] {
			data.WriteString(hexagon(cell, 0.86))
		} else {
			data.WriteString(hexagon(cell, 0.22))
		}
	}
	for _, cell := range corners[1:] {
		marks.WriteString(hexagon(cell, 0.86))
	}
	fmt.Fprintf(p.canvas.Writer, "<g id=\"frame-code\"><path d=\"%s\" fill=\"%s\"/>\n<path d=\"%s\" fill=\"%s\"/>\n<path d=\"%s\" stroke=\"%s\" stroke-width=\"%s\"/></g>\n",
		data.String(), html.EscapeString(f.Color), marks.String(), html.EscapeString(f.AccentColor),
		hexagon(corners[0], 0.72), html.EscapeString(f.AccentColor), p.length(0.25*size))
}

// frameDefinitions returns one <defs> element with the clip path that ends the
// design at its own edges, or an empty string if the scene has no frame.
func frameDefinitions(scene Scene) string {
	if scene.Frame.Style == "" {
		return ""
	}
	return fmt.Sprintf(`<defs><clipPath id="%s"><rect x="0" y="0" width="%s" height="%s"/></clipPath></defs>`,
		frameClipPathID, formatFloat(scene.Width*unitsPerInch), formatFloat(scene.Height*unitsPerInch))
}

// frameTransform returns the attributes of the group that holds the design of a
// scene with a frame.
func frameTransform(scene Scene) []string {
	x, y, scale := scene.Frame.Placement(scene.Width, scene.Height)
	return []string{
		`id="frame-design"`,
		fmt.Sprintf(`transform="translate(%.3f %.3f) scale(%.6f)"`, x*unitsPerInch, y*unitsPerInch, scale),
		fmt.Sprintf(`clip-path="url(#%s)"`, frameClipPathID),
	}
}

// TraceLength returns the total length of the lines that the traces of the scene
// draw, in inches, at the size at which the scene shows its design.
func TraceLength(scene Scene) float64 {
	total := 0.0
	for _, layer := range scene.Layers {
		for _, trace := range layer.Traces {
			points := trace.Points
			if !trace.HideTerminal && !trace.Closed {
				points = TrimEndpoint(points, scene.NodeRadius)
			}
			for i := 1; i < len(points); i++ {
				total += math.Hypot(points[i].X-points[i-1].X, points[i].Y-points[i-1].Y)
			}
		}
	}
	_, _, scale := scene.Frame.Placement(scene.Width, scene.Height)
	return total * scale
}
