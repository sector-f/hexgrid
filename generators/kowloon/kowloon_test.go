package kowloon

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/gridgeom"
)

func testOptions(place string, seed int64) Options {
	o := DefaultOptions()
	o.Place, o.Seed = place, &seed
	return o
}

// testTown returns the finished drawing of a place.
func testTown(t *testing.T, o Options) *town {
	t.Helper()
	o, err := normalizeOptions(o)
	if err != nil {
		t.Fatal(err)
	}
	result, err := buildTown(t.Context(), o)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// laidOut returns the layout of a place without drawing it, which is much faster.
func laidOut(t *testing.T, place string, seed int64) *town {
	t.Helper()
	o := testOptions(place, seed)
	w, h := int(o.Width/(o.Pitch*sqrt3)), int(o.Height/o.Pitch)
	return newTown(o, place, nil, w, h)
}

func TestGenerateIsDeterministic(t *testing.T) {
	for _, place := range Places() {
		t.Run(place, func(t *testing.T) {
			t.Parallel()
			first, err := Generate(testOptions(place, 7))
			if err != nil {
				t.Fatal(err)
			}
			if second, err := Generate(testOptions(place, 7)); err != nil || first != second {
				t.Errorf("the same seed gives another picture (error %v)", err)
			}
			if other, err := Generate(testOptions(place, 8)); err != nil || first == other {
				t.Errorf("another seed gives the same picture (error %v)", err)
			}
		})
	}
}

// TestAutoChoosesEveryPlace also checks that naming the place that the seed would
// choose does not change the picture.
func TestAutoChoosesEveryPlace(t *testing.T) {
	t.Parallel()
	seen := map[string]bool{}
	for seed := range int64(60) {
		seen[places[stageRand(seed, stagePlace).Intn(len(places))]] = true
	}
	if len(seen) != len(places) {
		t.Errorf("60 seeds choose only the places %v", seen)
	}
	auto := testTown(t, testOptions(PlaceAuto, 3))
	named := testTown(t, testOptions(auto.place, 3))
	if !reflect.DeepEqual(auto.lines, named.lines) || !reflect.DeepEqual(auto.dots, named.dots) {
		t.Errorf("naming the place %s changes the picture", auto.place)
	}
}

func TestMetadataReproducesTheSVG(t *testing.T) {
	t.Parallel()
	o := testOptions(PlaceAuto, 11)
	o.Words, o.Reflections, o.SignCount = []string{"tea", " bar "}, ReflectionsNone, 6
	svg, err := Generate(o)
	if err != nil {
		t.Fatal(err)
	}
	metadata, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	read, err := OptionsFromMetadata(metadata)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"TEA", "BAR"}; !reflect.DeepEqual(read.Words, want) {
		t.Errorf("the words are %q, want %q", read.Words, want)
	}
	if again, err := Generate(read); err != nil || again != svg {
		t.Errorf("the metadata gives another SVG (error %v)", err)
	}
	metadata.AlgorithmVersion++
	if _, err := OptionsFromMetadata(metadata); !errors.Is(err, ErrAlgorithmVersionMismatch) {
		t.Errorf("the error for another version is %v", err)
	}
	metadata.Generator = "city"
	if _, err := OptionsFromMetadata(metadata); err == nil {
		t.Error("expected an error for another generator")
	}
}

func TestGenerateStopsWhenTheContextIsDone(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := GenerateContext(ctx, DefaultOptions()); !errors.Is(err, context.Canceled) {
		t.Errorf("the error is %v, want one that wraps context.Canceled", err)
	}
}

func TestInvalidOptions(t *testing.T) {
	for name, edit := range map[string]func(*Options){
		"unknown place":       func(o *Options) { o.Place = "beach" },
		"pointy orientation":  func(o *Options) { o.Orientation = "pointy" },
		"empty second color":  func(o *Options) { o.SecondColor = " " },
		"empty lamp color":    func(o *Options) { o.LampColor = "" },
		"too many signs":      func(o *Options) { o.SignCount = 201 },
		"negative signs":      func(o *Options) { o.SignCount = -1 },
		"busyness above 1":    func(o *Options) { o.Busyness = 1.1 },
		"unknown reflections": func(o *Options) { o.Reflections = "bright" },
		"long word":           func(o *Options) { o.Words = []string{"ABCDEFGHIJK"} },
		"word with a digit":   func(o *Options) { o.Words = []string{"R2D2"} },
		"too many words":      func(o *Options) { o.Words = strings.Split(strings.Repeat("A ", 201), " ") },
		"wide traces":         func(o *Options) { o.TraceStrokeWidth = o.Pitch / 2 },
	} {
		o := DefaultOptions()
		edit(&o)
		if err := o.Validate(); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	if err := DefaultOptions().Validate(); err != nil {
		t.Error(err)
	}
}

// TestCanvasSizes checks that every place fits every canvas, or that the error says
// that the canvas is too small.
func TestCanvasSizes(t *testing.T) {
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			t.Parallel()
			for _, size := range [][2]float64{{0.5, 0.5}, {2.2, 2.2}, {3, 12}, {12, 3}, {20, 11}, {0.1, 10}} {
				o := testOptions(place, 2)
				o.Width, o.Height = size[0], size[1]
				if _, err := Generate(o); err != nil && (min(size[0], size[1]) >= 2.2 || !strings.Contains(err.Error(), "too small")) {
					t.Errorf("on %g by %g inches: %v", size[0], size[1], err)
				}
			}
		})
	}
}

func TestExtremeOptions(t *testing.T) {
	for _, place := range places {
		t.Run(place, func(t *testing.T) {
			t.Parallel()
			for _, busyness := range []float64{0, 1} {
				o := testOptions(place, 9)
				o.Busyness, o.SignCount = busyness, int(busyness*maxSignCount)
				o.Words = []string{"LONGWORDS"} // too long for a shop
				if _, err := Generate(o); err != nil {
					t.Errorf("with a busyness of %g: %v", busyness, err)
				}
			}
		})
	}
}

func TestReflectionsOnlyAddDots(t *testing.T) {
	t.Parallel()
	o := testOptions(PlaceMarket, 4)
	faint := testTown(t, o)
	o.Reflections = ReflectionsNone
	none := testTown(t, o)
	if !reflect.DeepEqual(faint.lines, none.lines) {
		t.Error("the reflections change the lines")
	}
	count := 0
	for p, d := range faint.dots {
		if d.part == reflections {
			count++
			if d.size > 0.3 || d.light > 0.25 {
				t.Errorf("a reflection has a size of %g and a light of %g, want faint ones", d.size, d.light)
			}
		} else if none.dots[p] != d {
			t.Errorf("the reflections change the dot at %v", p)
		}
	}
	if count == 0 || len(none.dots) != len(faint.dots)-count {
		t.Errorf("there are %d reflections among %d dots, and %d dots without them", count, len(faint.dots), len(none.dots))
	}
}

func TestAlphabet(t *testing.T) {
	known := map[string]int{}
	for bar := range barCount {
		for _, l := range lettersWithBar(bar) {
			known[fmt.Sprint(l)] = bar
		}
	}
	for seed := range int64(100) {
		var bars [barCount]int
		seen := map[look]bool{}
		for i, l := range newAlphabet(stageRand(seed, stageAlphabet)) {
			bar, ok := known[fmt.Sprint(l)]
			if !ok || seen[l.look()] {
				t.Errorf("seed %d: the letter %c is unknown or looks like another one", seed, 'A'+i)
			}
			bars[bar]++
			seen[l.look()] = true
		}
		if slices.Max(bars[:])-slices.Min(bars[:]) > 1 {
			t.Errorf("seed %d: the numbers of letters with each bar are %v, want them to be about equal", seed, bars)
		}
	}
}

// TestLetterShapes checks the structure of every letter that can appear on a sign.
func TestLetterShapes(t *testing.T) {
	type point = [2]int
	for bar, count := range []int{barTop: 167, barLeft: 285, barRight: 285} {
		letters := lettersWithBar(bar)
		if len(letters) != count {
			t.Errorf("there are %d letters with the bar %d, want %d; review the new ones before you change this number", len(letters), bar, count)
		}
		looks := map[look]bool{}
		for i, l := range letters {
			// next holds the neighbors that lines connect each point to.
			next := map[point][]point{}
			for _, s := range l {
				for p := s[0]; p != s[1]; {
					q := point{p[0] + sign(s[1][0]-p[0]), p[1] + sign(s[1][1]-p[1])}
					if slices.Contains(next[p], q) {
						t.Errorf("bar %d, letter %d: two strokes overlap", bar, i)
					}
					next[p], next[q] = append(next[p], q), append(next[q], p)
					p = q
				}
			}
			// away returns the distance of a point from the bar.
			away := func(p point) int { return []int{p[1], p[0], letterColumns - 1 - p[0]}[bar] }
			for y := range letterRows {
				for x := range letterColumns {
					p := point{x, y}
					if len(next[p]) > 3 {
						t.Errorf("bar %d, letter %d: %d lines meet at %v, want at most 3", bar, i, len(next[p]), p)
					}
					// A line that ends must run away from the bar, or be the bar.
					if len(next[p]) == 1 && away(next[p][0]) != max(0, away(p)-1) {
						t.Errorf("bar %d, letter %d: the line that ends at %v does not run away from the bar", bar, i, p)
					}
					want := [2]bool{slices.Contains(next[p], point{x + 1, y}), slices.Contains(next[p], point{x, y + 1})}
					if got := l.look()[y][x]; got != want {
						t.Errorf("bar %d, letter %d: the look at %v is %v, want %v", bar, i, p, got, want)
					}
				}
			}
			if looks[l.look()] {
				t.Errorf("bar %d, letter %d: another letter looks the same", bar, i)
			}
			looks[l.look()] = true
		}
	}
}

// TestLettersKeepTheirDistance checks that the letters of a word never touch.
func TestLettersKeepTheirDistance(t *testing.T) {
	for size := 1; size <= 3; size++ {
		if gap := columnHeight(2, size) - columnHeight(1, size) - (letterRows-1)*size; gap <= size {
			t.Errorf("size %d: the letters of a column are %d apart, want more than their shortest stroke", size, gap)
		}
		if gap := rowWidth(2, size) - rowWidth(1, size) - (letterColumns-1)*size; gap <= size {
			t.Errorf("size %d: the letters of a row are %d apart, want more than their shortest stroke", size, gap)
		}
	}
}

// TestLettersReadFromLeftToRight writes a letter that looks like an L on both kinds
// of walls, also in a mirrored picture. Its tall stroke must be on the left.
func TestLettersReadFromLeftToRight(t *testing.T) {
	for _, mirrored := range []bool{false, true} {
		for _, onY := range []bool{false, true} {
			tw := emptyTown(mirrored)
			tw.alphabet[0] = letter{{{0, 0}, {0, 4}}, {{0, 4}, {2, 4}}}
			w := side{s: tw.space, onY: onY}
			tw.write(w.front(0, 10, 0, 0, 14), mark{accent, signs, 1}, "A", 2, tubes, false)
			tw.settle()
			tall, left := 0, 1000
			for e := range tw.lines {
				a, b := tw.cell(e.a), tw.cell(e.b)
				left = min(left, a.Q, b.Q)
				if a.Q == b.Q {
					tall = a.Q
				}
			}
			if len(tw.lines) != 12 || tall != left {
				t.Errorf("mirrored %t, wall facing y %t: the tall stroke is in column %d of a letter with %d lines that starts in column %d", mirrored, onY, tall, len(tw.lines), left)
			}
		}
	}
}

func TestPictures(t *testing.T) {
	for i, picture := range pictures {
		for _, row := range picture {
			if len(row) != len(picture[0]) || strings.Trim(row, ".#o") != "" {
				t.Errorf("picture %d has the row %q, want %d characters that are \".\", \"#\", or \"o\"", i, row, len(picture[0]))
			}
		}
	}
}

// TestPicturesHaveClosedOutlines draws every picture on both kinds of walls. Each
// outline must be closed, so an even number of lines must meet at every point.
func TestPicturesHaveClosedOutlines(t *testing.T) {
	for i, picture := range pictures {
		for _, onY := range []bool{false, true} {
			tw := emptyTown(false)
			w := side{s: tw.space, onY: onY}
			m := mark{accent, signs, 1}
			tw.drawPicture(w.front(0, 18, 0, 0, 14), picture, m, m, true)
			tw.settle()
			ends := map[pt]int{}
			for e := range tw.lines {
				ends[e.a]++
				ends[e.b]++
			}
			for p, n := range ends {
				if n%2 != 0 {
					t.Errorf("picture %d, wall facing y %t: %d lines meet at %v", i, onY, n, p)
				}
			}
			if len(tw.lines) == 0 || len(tw.dots) == 0 {
				t.Errorf("picture %d, wall facing y %t: there are %d lines and %d dots", i, onY, len(tw.lines), len(tw.dots))
			}
		}
	}
}

// emptyTown returns a town without buildings to draw on.
func emptyTown(mirrored bool) *town {
	var cells []hexgrid.GridPosition
	for _, c := range gridgeom.Cells(6, 6, 0.1, "flat", 0, DefaultOptions().Outline()) {
		cells = append(cells, hexgrid.GridPosition{Q: c.Q, R: c.R})
	}
	tw := &town{space: &space{art: newArt(cells, 30, 60, mirrored), rng: rand.New(rand.NewSource(1))}}
	tw.look()
	return tw
}

// TestNearerLinesWin hangs a string in front of an edge and of some dots that were
// drawn before it.
func TestNearerLinesWin(t *testing.T) {
	tw := emptyTown(false)
	far, near := mark{accent, scenery, 1}, mark{third, lamps, 1}
	string3 := func(m mark, up int) { // points that differ by v3{1, 1, 1} look the same
		tw.line3(m, v3{up, up, up}, v3{10 + up, up, up})
	}
	tw.dot3(far, v3{4, 0, 0}, 0.5, filled)
	string3(far, 0)
	tw.settle()
	if d := tw.dots[tw.project(v3{4, 0, 0})]; d.mark != far {
		t.Errorf("a line removes a dot on the same surface")
	}
	string3(near, 5)
	string3(far, 2)
	tw.settle()
	if len(tw.lines) != 10 {
		t.Errorf("there are %d lines, want 10", len(tw.lines))
	}
	for e, m := range tw.lines {
		if m != near {
			t.Errorf("the line at %v has the mark %v, want the one in front", e, m)
		}
	}
	if len(tw.dots) != 0 {
		t.Errorf("%d dots behind the line remain", len(tw.dots))
	}
}

// TestNearerDotsWin puts a dot in front of a line. It hides a line of another thing,
// but it does not interrupt the outline of its own.
func TestNearerDotsWin(t *testing.T) {
	for _, other := range []bool{false, true} {
		tw := emptyTown(false)
		m := mark{accent, scenery, 1}
		tw.dot3(m, v3{5, 2, 2}, 0.5, filled) // looks the same as v3{3, 0, 0}
		if other {
			tw.painting = 1
		}
		tw.line3(m, v3{0, 0, 0}, v3{10, 0, 0})
		tw.settle()
		lines, dots := 10, 0
		if other {
			lines, dots = 8, 1
		}
		if len(tw.lines) != lines || len(tw.dots) != dots {
			t.Errorf("line of another thing %t: there are %d lines and %d dots, want %d and %d", other, len(tw.lines), len(tw.dots), lines, dots)
		}
	}
}

func TestVocabulary(t *testing.T) {
	v := newVocabulary([]string{"TEA", "BAR", "HOTEL"}, rand.New(rand.NewSource(1)))
	seen := map[string]int{}
	for range 6 {
		word := v.pick(3)
		v.use(word)
		seen[word]++
	}
	if seen["TEA"] != 3 || seen["BAR"] != 3 {
		t.Errorf("the short words are used %v times, want 3 times each", seen)
	}
	if word := v.pick(5); word != "HOTEL" {
		t.Errorf("the next word is %q, want the unused one", word)
	}
	if word := v.pick(2); word != "" {
		t.Errorf("%q is too long", word)
	}
	if _, err := normalizeWords(defaultWords); err != nil {
		t.Error(err)
	}
}

// TestTraffic checks that every road has two vans in different lanes that drive in
// opposite directions, away from the bends, and a zebra crossing.
func TestTraffic(t *testing.T) {
	t.Parallel()
	for _, place := range []string{PlaceRailway, PlaceSideAlley, PlaceInsideCorner, PlaceStreetCorner} {
		for seed := range int64(40) {
			town := laidOut(t, place, seed)
			if town.crossing == nil {
				t.Errorf("%s, seed %d: there is no crossing", place, seed)
			}
			if len(town.vans) != 2 {
				t.Errorf("%s, seed %d: there are %d vans, want 2", place, seed, len(town.vans))
				continue
			}
			for _, v := range town.vans {
				near := false
				switch d, _ := town.dist(v.o.x, v.o.y); d {
				case nearLane:
					near = true
				case farLane:
				default:
					t.Errorf("%s, seed %d: a van is %d steps from the wall", place, seed, d)
				}
				if v.toward != ((v.onY == near) != town.mirrored) {
					t.Errorf("%s, seed %d: a van drives on the right", place, seed)
				}
				d, _ := town.dist(v.o.x, v.o.y)
				if !town.straight(v.o, d, -3, vanLength+3) {
					t.Errorf("%s, seed %d: a van is in a bend", place, seed)
				}
			}
			if town.vans[0].toward == town.vans[1].toward {
				t.Errorf("%s, seed %d: both vans drive in the same direction", place, seed)
			}
			if town.vans[0].vanShape().near(town.vans[1].vanShape(), 0) {
				t.Errorf("%s, seed %d: one van covers the other", place, seed)
			}
		}
	}
}

// TestSignsKeepTheirDistance checks that the signs cover neither each other nor the
// landmarks, such as the stairs.
func TestSignsKeepTheirDistance(t *testing.T) {
	t.Parallel()
	for _, place := range places {
		total := 0
		for seed := range int64(10) {
			town := laidOut(t, place, seed)
			total += town.signCount
			for i, a := range town.signShapes {
				if nearAny(a, town.signShapes[:i], 0) || nearAny(a, town.landmarks, 0) {
					t.Errorf("%s, seed %d: a sign covers another one or a landmark", place, seed)
				}
			}
		}
		// The walls of some places have no room for all 14 signs, and a cutaway has
		// room only in its alleys.
		want := 70
		if place == PlaceCutaway {
			want = 50
		}
		if total < want {
			t.Errorf("%s: 10 pictures have only %d signs, want at least %d", place, total, want)
		}
	}
}

// TestLowCanvasesHaveSigns checks that a canvas without room for the large first sign
// still has smaller ones.
func TestLowCanvasesHaveSigns(t *testing.T) {
	t.Parallel()
	for _, place := range places {
		total := 0
		for seed := range int64(6) {
			o := testOptions(place, seed)
			o.Width, o.Height = 10, 6
			total += newTown(o, place, nil, int(o.Width/(o.Pitch*sqrt3)), int(o.Height/o.Pitch)).signCount
		}
		t.Logf("%s: %d signs", place, total)
		if total < 6 {
			t.Errorf("%s: 6 low pictures have only %d signs, want at least 6", place, total)
		}
	}
}

// TestZoomingOutKeepsTheForegroundInPlace checks that a canvas with more rows shows more
// of the walls, not a larger empty field in front of the place.
func TestZoomingOutKeepsTheForegroundInPlace(t *testing.T) {
	for place, c := range cameras {
		// below returns which part of the canvas is below the front of the place.
		below := func(h int) float64 {
			_, y := c.origin(60, h)
			return (float64(h-y) - c.front) / float64(2*h)
		}
		usual := below(usualRows)
		for _, h := range []int{usualRows + 30, 2 * usualRows, 4 * usualRows} {
			if got := below(h); got > usual+0.01 || got < min(usual, 0)-0.01 {
				t.Errorf("%s: with %d rows, %.3f of the canvas is below the front, want %.3f", place, h, got, usual)
			}
		}
	}
}

// TestNoGroundBehindTheCity checks that the paving ends at the walls, so that it does not
// show in the sky.
func TestNoGroundBehindTheCity(t *testing.T) {
	t.Parallel()
	for _, place := range []string{PlaceMarket, PlaceCourtyard, PlaceCanal, PlaceRailway, PlaceStairs, PlaceInsideCorner} {
		o := testOptions(place, 3)
		o.Scale = 0.6
		o.Canvas = o.Canvas.Design()
		town := testTown(t, o)
		for _, s := range town.groundSpots() {
			if s.p.x < 0 {
				t.Errorf("%s: there is ground at %v, behind the walls", place, s.p)
				break
			}
		}
	}
}

// TestPictureDoesNotDependOnTheOrderOfDrawing draws a neighborhood again with its
// lines and dots in another order.
func TestPictureDoesNotDependOnTheOrderOfDrawing(t *testing.T) {
	t.Parallel()
	for _, place := range places {
		tw := testTown(t, testOptions(place, 5))
		lines, dots := tw.lines, tw.dots
		tw.rng.Shuffle(len(tw.drawnLines), func(i, j int) {
			tw.drawnLines[i], tw.drawnLines[j] = tw.drawnLines[j], tw.drawnLines[i]
		})
		tw.rng.Shuffle(len(tw.drawnDots), func(i, j int) {
			tw.drawnDots[i], tw.drawnDots[j] = tw.drawnDots[j], tw.drawnDots[i]
		})
		tw.settle()
		if !reflect.DeepEqual(lines, tw.lines) || !reflect.DeepEqual(dots, tw.dots) {
			t.Errorf("%s: the picture depends on the order of the drawing", place)
		}
	}
}

// TestNothingStandsInClaimedSpace checks that no part of a thing is in the space of
// another one, for example below the roof of a stall or on a bridge.
func TestNothingStandsInClaimedSpace(t *testing.T) {
	t.Parallel()
	for _, place := range []string{PlaceMarket, PlaceCourtyard, PlaceCanal, PlaceStairs, PlaceAlley, PlaceInsideCorner, PlaceSideAlley} {
		for seed := int64(1); seed <= 4; seed++ {
			tw := testTown(t, testOptions(place, seed))
			if len(tw.rooms) == 0 {
				t.Errorf("%s, seed %d: nothing claims space", place, seed)
			}
			for _, c := range tw.rooms {
				for _, b := range tw.boxes {
					if b.object != c.object && b.overlaps(c.lo, c.hi) {
						t.Errorf("%s, seed %d: the box from %v to %v is in the space from %v to %v", place, seed, b.lo, b.hi, c.lo, c.hi)
					}
				}
			}
		}
	}
}

// TestClaim checks that nothing is drawn in the space of another thing, like a railing
// that would cross a bridge.
func TestClaim(t *testing.T) {
	tw := emptyTown(false)
	tw.object = 1
	tw.claim(v3{-4, -4, 0}, v3{4, 4, 8})
	tw.object, tw.painting = 2, 2
	m := mark{base, ground, 1}
	if tw.line3(m, v3{0, -4, 3}, v3{0, 4, 3}) || tw.dot3(m, v3{0, 0, 3}, 1, filled) {
		t.Error("something is drawn in the space of another thing")
	}
	if !tw.line3(m, v3{4, -4, 3}, v3{4, 4, 3}) {
		t.Error("nothing is drawn on the surface of the space")
	}
	tw.painting = 1
	if !tw.line3(m, v3{0, -4, 3}, v3{0, 4, 3}) {
		t.Error("a thing is not drawn in its own space")
	}
}

// TestRailingDoesNotCrossBoats checks that the boats are in open water. The railing of
// the bank in front of them is see-through, so they would seem to overlap it.
func TestRailingDoesNotCrossBoats(t *testing.T) {
	const bank, long = canalBank, 400
	railings := []shape{
		shapeOf(v3{bank, bank, 0}, v3{bank, long, 3}),
		shapeOf(v3{bank, bank, 0}, v3{long, bank, 3}),
	}
	for seed := int64(1); seed <= 4; seed++ {
		tw := testTown(t, testOptions(PlaceCanal, seed))
		boats := map[int]shape{}
		for _, b := range tw.boxes {
			if b.lo.z == -7 && !b.wet { // a hull, which is the lowest part of a boat
				boats[b.object] = shapeOf(b.lo, b.hi)
			}
		}
		if len(boats) != 3 {
			t.Errorf("seed %d: there are %d boats, want 3", seed, len(boats))
		}
		for _, b := range tw.boxes {
			if _, ok := boats[b.object]; ok && nearAny(shapeOf(b.lo, b.hi), railings, 1) {
				t.Errorf("seed %d: the railing crosses a boat at %v", seed, b.lo)
			}
		}
	}
}

// TestRipplesTouchNothing checks that no ripple seems to be a rope between two things.
func TestRipplesTouchNothing(t *testing.T) {
	for seed := int64(1); seed <= 4; seed++ {
		tw := testTown(t, testOptions(PlaceCanal, seed))
		ends := map[pt]bool{}
		for e, m := range tw.lines {
			if m != ripple {
				ends[e.a], ends[e.b] = true, true
			}
		}
		count := 0
		for e, m := range tw.lines {
			if m != ripple {
				continue
			}
			if count++; ends[e.a] || ends[e.b] {
				t.Errorf("seed %d: the ripple at %v touches another line", seed, e)
			}
		}
		if count == 0 {
			t.Errorf("seed %d: there are no ripples", seed)
		}
	}
}

// TestShapes compares the outlines of boxes with the triangles that they cover.
func TestShapes(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	random := func() (lo, hi v3) {
		lo = v3{rng.Intn(10), rng.Intn(10), rng.Intn(10)}
		return lo, lo.add(v3{1 + rng.Intn(6), 1 + rng.Intn(6), 1 + rng.Intn(6)})
	}
	covered := func(lo, hi v3) map[int]bool {
		s := &space{art: &art{w: 40, h: 60}}
		s.addPlain(lo, hi)
		s.look()
		result := map[int]bool{}
		for i, f := range s.view {
			if f != nothing {
				result[i] = true
			}
		}
		return result
	}
	for range 200 {
		aLo, aHi := random()
		bLo, bHi := random()
		a, b := covered(aLo, aHi), covered(bLo, bHi)
		overlap := false
		for i := range a {
			overlap = overlap || b[i]
		}
		if got := shapeOf(aLo, aHi).near(shapeOf(bLo, bHi), 0); got != overlap {
			t.Errorf("the outlines of %v-%v and %v-%v overlap: %t, want %t", aLo, aHi, bLo, bHi, got, overlap)
		}
	}
}

func TestReddest(t *testing.T) {
	for _, tt := range []struct {
		colors [colorCount]string
		want   int
	}{
		{DefaultOptions().colors(), third},
		{[colorCount]string{"#f00", "#3df2b4", "#ff5fd2", "#5ab8ff", "#ffd23f"}, second},
		{[colorCount]string{"red", "pink", "cyan", "red", "gold"}, accent},
		{[colorCount]string{"#fff", "#fff", "#0ff", "#f00", "#ffb347"}, third},
		{[colorCount]string{"#8c3350", "#38dfff", "#ff2b4e", "#ff5a34", "#ff9d5c"}, second},
	} {
		if got := reddest(tt.colors); got != tt.want {
			t.Errorf("the reddest of %v is %d, want %d", tt.colors, got, tt.want)
		}
	}
}
