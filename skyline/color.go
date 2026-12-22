package skyline

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

type rgb [3]float64

// hex reads a color such as #ff8800. The prototype supports no other notation.
func hex(s string) rgb {
	n, err := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil {
		panic(fmt.Sprintf("skyline: unsupported color %q", s))
	}
	return rgb{float64(n >> 16), float64(n >> 8 & 255), float64(n & 255)}
}

func (c rgb) String() string {
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(c[0])), int(math.Round(c[1])), int(math.Round(c[2])))
}

func (c rgb) mix(d rgb, t float64) rgb {
	t = max(0, min(1, t))
	return rgb{c[0] + (d[0]-c[0])*t, c[1] + (d[1]-c[1])*t, c[2] + (d[2]-c[2])*t}
}

func hash(n ...uint64) uint64 {
	h := uint64(14695981039346656037)
	for _, v := range n {
		h ^= v
		h *= 0x9E3779B97F4A7C15
		h ^= h >> 29
	}
	return h
}

// chance turns a hash into a number from 0 to 1.
func chance(h uint64) float64 { return float64(hash(h, 3)>>11) / (1 << 53) }
