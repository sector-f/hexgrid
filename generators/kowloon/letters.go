package kowloon

import (
	"math/rand"
	"slices"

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

// alphabet holds the invented letter for each letter from A to Z.
type alphabet [letterCount]letter

// The sides of a letter where its bar can be.
const (
	barTop = iota
	barLeft
	barRight
	barCount
)

// newAlphabet chooses an alphabet. It takes about as many letters with their bar on
// one side as on another, and no two letters that look the same.
func newAlphabet(rng *rand.Rand) alphabet {
	var pools [barCount][]letter
	for bar := range pools {
		pools[bar] = lettersWithBar(bar)
		rng.Shuffle(len(pools[bar]), func(i, j int) {
			pools[bar][i], pools[bar][j] = pools[bar][j], pools[bar][i]
		})
	}
	var result alphabet
	seen := map[look]bool{}
	first := rng.Intn(barCount)
	for n, i := range rng.Perm(letterCount) {
		pool := &pools[(first+n)%barCount]
		for seen[(*pool)[0].look()] {
			*pool = (*pool)[1:]
		}
		result[i] = (*pool)[0]
		seen[result[i].look()] = true
	}
	return result
}

// look tells for each point of a letter whether a line leads from it to the right
// and down. Letters that look the same have the same look, even if they consist of
// different strokes.
type look [letterRows][letterColumns][2]bool

func (l letter) look() look {
	var result look
	for _, s := range l {
		for x := min(s[0][0], s[1][0]); x < max(s[0][0], s[1][0]); x++ {
			result[s[0][1]][x][0] = true
		}
		for y := min(s[0][1], s[1][1]); y < max(s[0][1], s[1][1]); y++ {
			result[y][s[0][0]][1] = true
		}
	}
	return result
}

// lettersWithBar returns every letter that has its bar on the given side.
//
// A letter consists of a bar along one whole side of its box and of straight strokes
// that start at the bar and run away from it. At least one stroke reaches the other
// side of the box. A link can join two strokes that are next to each other, so that
// they enclose a space. A letter has nothing else, and at most one link.
func lettersWithBar(bar int) []letter {
	// across is the number of points along the bar, and depth is the length of the
	// longest strokes.
	across, depth := letterRows, letterColumns-1
	if bar == barTop {
		across, depth = letterColumns, letterRows-1
	}
	// at returns the point that is i points along the bar and d away from it.
	at := func(i, d int) [2]int {
		switch bar {
		case barTop:
			return [2]int{i, d}
		case barLeft:
			return [2]int{d, i}
		}
		return [2]int{depth - d, i}
	}

	var letters []letter
	// lengths holds the length of the stroke at each point of the bar. 0 is no stroke.
	var extend func(lengths []int)
	extend = func(lengths []int) {
		if len(lengths) < across {
			for length := range depth + 1 {
				extend(append(slices.Clone(lengths), length))
			}
			return
		}
		l := letter{{at(0, 0), at(across-1, 0)}}
		var strokes []int
		for i, length := range lengths {
			if length > 0 {
				l = append(l, stroke{at(i, 0), at(i, length)})
				strokes = append(strokes, i)
			}
		}
		// A letter with one stroke is too plain, and one with a stroke at each of the
		// five points along a wall is too dense.
		if len(strokes) < 2 || len(strokes) > 4 || slices.Max(lengths) < depth {
			return
		}
		letters = append(letters, l)
		for n, j := range strokes[1:] {
			i := strokes[n]
			for d := 2; d <= min(lengths[i], lengths[j]); d++ {
				letters = append(letters, append(slices.Clone(l), stroke{at(i, d), at(j, d)}))
			}
		}
	}
	extend(nil)
	return letters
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
