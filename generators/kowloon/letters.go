package kowloon

import (
	"math/rand"
	"slices"
	"strings"

	"github.com/sector-f/hexgrid"
)

// A letter has letterColumns by letterRows points.
const (
	letterColumns = 3
	letterRows    = 5
	letterCount   = 26
)

// stroke is a straight line between two points of a letter. The first coordinate
// runs to the right and the second one down.
type stroke [2][2]int

type letter []stroke

// strokePool lists the strokes that letters consist of.
var strokePool = []stroke{
	{{0, 0}, {0, 4}}, {{2, 0}, {2, 4}}, {{1, 0}, {1, 4}},
	{{0, 0}, {0, 2}}, {{2, 2}, {2, 4}}, {{0, 2}, {0, 4}}, {{2, 0}, {2, 2}}, {{1, 2}, {1, 4}}, {{1, 0}, {1, 2}},
	{{0, 0}, {2, 0}}, {{0, 1}, {2, 1}}, {{0, 2}, {2, 2}}, {{0, 3}, {2, 3}}, {{0, 4}, {2, 4}},
	{{0, 0}, {1, 0}}, {{1, 2}, {2, 2}}, {{1, 4}, {2, 4}}, {{0, 2}, {1, 2}},
}

// alphabet holds the invented letter for each letter from A to Z.
type alphabet [letterCount]letter

// newAlphabet invents an alphabet. Every letter is connected, fills its whole box,
// and differs from the others.
func newAlphabet(rng *rand.Rand) alphabet {
	var result alphabet
	seen := map[string]bool{}
	for i := 0; i < letterCount; {
		var l letter
		for _, j := range rng.Perm(len(strokePool))[:3+rng.Intn(3)] {
			l = append(l, strokePool[j])
		}
		look, ok := l.look()
		if !ok || seen[look] {
			continue
		}
		seen[look] = true
		result[i] = l
		i++
	}
	return result
}

// look returns a text that is the same for all letters that look the same. It
// reports false if the letter is not suitable: if strokes overlap, if it is not
// connected, if it does not fill its box, or if it has too few or too many strokes.
func (l letter) look() (string, bool) {
	units := map[[2][2]int]bool{}
	next := map[[2]int][][2]int{}
	for _, s := range l {
		for p := s[0]; p != s[1]; {
			q := [2]int{p[0] + sign(s[1][0]-p[0]), p[1] + sign(s[1][1]-p[1])}
			if units[[2][2]int{p, q}] {
				return "", false
			}
			units[[2][2]int{p, q}] = true
			next[p], next[q] = append(next[p], q), append(next[q], p)
			p = q
		}
	}
	if len(units) < 6 || len(units) > 10 {
		return "", false
	}
	reached, queue := map[[2]int]bool{l[0][0]: true}, [][2]int{l[0][0]}
	var columns [letterColumns]bool
	var rows [letterRows]bool
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		columns[p[0]], rows[p[1]] = true, true
		for _, q := range next[p] {
			if !reached[q] {
				reached[q] = true
				queue = append(queue, q)
			}
		}
	}
	if len(reached) != len(next) || !columns[0] || !columns[letterColumns-1] || !rows[0] || !rows[letterRows-1] {
		return "", false
	}
	var look strings.Builder
	for y := range letterRows {
		for x := range letterColumns {
			for _, q := range [][2]int{{x + 1, y}, {x, y + 1}} {
				if units[[2][2]int{{x, y}, q}] {
					look.WriteByte('1')
				} else {
					look.WriteByte('0')
				}
			}
		}
	}
	return look.String(), true
}

// defaultWords is what the signs say if the options have no words. The short ones
// fit above the shops.
var defaultWords = []string{
	"HOTEL", "NOODLES", "PHARMACY", "DENTIST", "PAWNSHOP", "LOANS", "CASINO", "RAMEN", "KARAOKE", "MAHJONG",
	"SAUNA", "ARCADE", "TATTOO", "BARBER", "CLINIC", "BAKERY", "DUMPLINGS", "TAILOR", "MASSAGE", "OPTICS",
	"REPAIRS", "IMPLANTS", "MODEMS", "CHROME", "CIRCUITS", "HOSTEL", "NIGHTCLUB", "LAUNDRY", "TEAHOUSE", "BILLIARDS",
	"FISH", "MEAT", "RICE", "SOUP", "KEYS", "EATS", "TOYS", "WINE", "BAR", "TEA", "INN", "SPA", "GYM", "PHO", "SIM", "ATM", "TV", "PC",
}

// vocabulary hands out the words of the signs in a random order. It repeats a word
// only once every other word that fits has been used.
type vocabulary struct {
	// queue holds the words that were used longest ago first.
	queue []string
}

func newVocabulary(words []string, rng *rand.Rand) *vocabulary {
	if len(words) == 0 {
		words = defaultWords
	}
	v := &vocabulary{queue: slices.Clone(words)}
	rng.Shuffle(len(v.queue), func(i, j int) { v.queue[i], v.queue[j] = v.queue[j], v.queue[i] })
	return v
}

// pick returns the next word of at most length letters, or an empty string if there
// is none. The word counts as used only after a call of use.
func (v *vocabulary) pick(length int) string {
	for _, word := range v.queue {
		if len(word) <= length {
			return word
		}
	}
	return ""
}

func (v *vocabulary) use(word string) {
	i := slices.Index(v.queue, word)
	v.queue = append(slices.Delete(v.queue, i, i+1), word)
}

// The ways to draw letters.
const (
	// tubes draws each stroke as a line.
	tubes = iota
	// bulbs draws each stroke as a row of dots.
	bulbs
	// lightbox draws dark letters on a lit panel.
	lightbox
	writingCount
)

// burntOut is the share of the letters that hardly light up.
const burntOut = 0.1

// The height of a column of letters, and the width of a row of them.
func columnHeight(letters, size int) int {
	return letters*(letterRows*size+1) + 3
}
func rowWidth(letters, size int) int { return letters*(letterColumns*size+1) - size }

// write draws a word on a face, either from top to bottom or from left to right.
// size is the length of the shortest strokes.
func (t *town) write(f face, m mark, word string, size, writing int, down bool) {
	unlit := map[v3]bool{}
	at := func(u, v int) v3 {
		// In a mirrored picture, the letters must still run from left to right.
		if t.mirrored {
			u = f.w - u
		}
		return f.at(u, v)
	}
	for i, char := range word {
		m := m
		if len(word) > 1 && t.rng.Float64() < burntOut {
			m.light *= 0.15
		}
		u0, v0 := (f.w-(letterColumns-1)*size)/2, f.h-2-size/2-i*(letterRows*size+1)
		if !down {
			u0, v0 = (f.w-rowWidth(len(word), size))/2+i*(letterColumns*size+1), (f.h+(letterRows-1)*size)/2
		}
		for _, s := range t.alphabet[char-'A'] {
			p, q := at(u0+s[0][0]*size, v0-s[0][1]*size), at(u0+s[1][0]*size, v0-s[1][1]*size)
			if writing == tubes {
				t.line3(m, p, q)
				continue
			}
			step := v3{sign(q.x - p.x), sign(q.y - p.y), sign(q.z - p.z)}
			for ; ; p = p.add(step) {
				if unlit[p] = true; writing == bulbs {
					t.dot3(m, p, 0.5, filled)
				}
				if p == q {
					break
				}
			}
		}
	}
	if writing != lightbox {
		return
	}
	for u := 1; u < f.w; u++ {
		for v := 1; v < f.h; v++ {
			if p := f.at(u, v); !unlit[p] {
				t.dot3(m.at(m.light*(0.4+0.08*t.rng.Float64())), p, 0.5, hexgrid.ComponentStyleFilled)
			}
		}
	}
}
