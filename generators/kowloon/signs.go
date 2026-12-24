package kowloon

// The shapes of the hanging signs.
const (
	// blade is a tall sign that sticks out from the wall.
	blade = iota
	// square is a sign with a single letter that sticks out from the wall.
	square
	// board is a wide sign that lies on the wall.
	board
	// image is a sign with a picture. It sticks out from the wall or lies on it.
	image
)

const (
	// maxColumn and maxRow are the largest height of a blade and the largest width
	// of a board. A word that needs more space has smaller letters.
	maxColumn = 67
	maxRow    = 46
	// signGap is the usual smallest distance between two signs in the picture.
	signGap = 3
	// bigSignTries is how often hangSigns tries to find room for the first sign.
	bigSignTries = 300
	// innerWallTries is how long hangSigns prefers the wall inside a side alley, which
	// a low canvas may not show.
	innerWallTries = 1500
	// brokenSigns is the share of the signs that hardly light up.
	brokenSigns = 0.18
)

// hangSigns puts signs on the walls, at least gap apart in the picture.
func (t *town) hangSigns(count, gap int) {
	rng := t.rng
	for try := 0; try < 600*count && t.signCount < count; try++ {
		w := t.walls[rng.Intn(min(len(t.walls), t.mainWalls))]
		// The first sign is a large and bright one, unless the canvas is too low for it.
		first := t.signCount == 0 && try < bigSignTries
		if !first && t.signCount < 5 && t.innerWall > 0 && try < innerWallTries {
			w = t.walls[t.innerWall]
		}
		form := blade
		switch n := rng.Intn(12); {
		case first:
		case n < 2:
			form = square
		case n < 4:
			form = image
		case n < 6:
			form = board
		}
		size, writing := 1+rng.Intn(3), rng.Intn(writingCount)
		if first {
			size, writing = 3, lightbox
		}
		// Short words have a better chance to find room.
		word := t.words.pick(3 + rng.Intn(MaxWordLength-2))
		if word == "" {
			word = t.words.pick(MaxWordLength)
		}
		text, picture := word, []string(nil)
		flat := form == board
		var wide, tall int
		switch form {
		case blade:
			for size > 1 && columnHeight(len(word), size) > maxColumn {
				size--
			}
			wide, tall = 2*size+4, columnHeight(len(word), size)
		case square:
			text, size = word[:1], 2+rng.Intn(2)
			wide, tall = 2*size+4, letterRows*size+4
		case image:
			picture = pictures[rng.Intn(len(pictures))]
			flat = rng.Intn(2) == 0
			wide, tall = len(picture[0])+4, len(picture)+4
		case board:
			for size > 1 && rowWidth(len(word), size) > maxRow-4 {
				size--
			}
			wide, tall = rowWidth(len(word), size)+4, letterRows*size+3
			if writing == lightbox {
				writing = bulbs
			}
		}
		if size == 1 && form != image {
			writing = tubes
		}

		start := max(3, w.corner)
		at := start + rng.Intn(max(1, w.len-3-start))
		if at > w.len-3 {
			continue
		}
		floor := w.base(max(0, at-6))
		z := floor + shopHeight - 2 + rng.Intn(max(1, w.top-floor-shopHeight-tall))
		if z+tall > w.top-2 {
			continue
		}
		a0, a1, b0, b1 := at-2, at, 5, 5+wide
		if flat {
			a0, a1, b0, b1 = at, at+wide, 0, 6
			if a1 > w.len-2 {
				continue
			}
		}
		if !t.seen(w.p(a1, b1, z), 4) || !t.seen(w.p(a0, b0, z+tall), 4) {
			continue
		}
		outline := w.shape(a0, a1, b0, b1, z, z+tall)
		if nearAny(outline, t.signShapes, gap) || nearAny(outline, t.landmarks, 0) {
			continue
		}
		t.signShapes = append(t.signShapes, outline)
		if form != image {
			t.words.use(word)
		}
		light := 0.75 + 0.25*rng.Float64()
		if !first && rng.Float64() < brokenSigns {
			light = 0.22
		}
		t.signCount++
		t.hang(w, hanging{form, flat, text, picture, size, writing, mark{t.pick(), signs, light}, a0, a1, b0, b1, z, z + tall})
	}
}

// hanging is a sign on a wall.
type hanging struct {
	form                   int
	flat                   bool // lies on the wall
	text                   string
	picture                []string
	size, writing          int
	mark                   mark
	a0, a1, b0, b1, z0, z1 int
}

func (t *town) hang(w side, h hanging) {
	m := h.mark
	t.newObject()
	w.add(h.a0, h.a1, h.b0, h.b1, h.z0, h.z1, m.at(m.light*0.8))
	f := w.flank(h.a1, h.b0, h.b1, h.z0, h.z1)
	detail := m
	if h.form == image {
		detail.color = t.pick()
	}
	if h.flat {
		f = w.front(h.a0, h.a1, h.b1, h.z0, h.z1)
	}
	t.later(func() {
		switch {
		case h.form == image:
			t.drawPicture(f, h.picture, m, detail, h.writing != tubes)
		case h.form == board:
			t.rect(m.at(m.light*0.4), f, 1, 1, f.w-1, f.h-1)
			t.write(f, m, h.text, h.size, h.writing, false)
		default:
			if h.writing == tubes && h.size > 1 {
				t.rect(m.at(m.light*0.35), f, 1, 1, f.w-1, f.h-1)
			}
			t.write(f, m, h.text, h.size, h.writing, true)
		}
		if h.flat {
			return
		}
		// Two brackets hold the sign.
		for _, z := range []int{h.z0 + 3, h.z1 - 3} {
			for i := range 2 {
				t.line3(mark{base, details, 0.5}, w.p(h.a1-1, 0, z+i), w.p(h.a1-1, h.b0, z+i))
			}
		}
	})
	wide := h.b1 - h.b0
	if h.flat {
		wide = h.a1 - h.a0
	}
	for z := h.z0 + 4; z < h.z1; z += 8 {
		t.shine(w.p((h.a0+h.a1)/2, (h.b0+h.b1)/2, z), m.color, float64(min(wide, 12))*m.light*1.7)
	}
}
