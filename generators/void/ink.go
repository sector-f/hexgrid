package void

import (
	"cmp"
	"fmt"
	"math"
	"strings"

	"github.com/sector-f/hexgrid/geometry"
)

// ink is an amount of red, green, and blue light. Light adds up, so the values are linear.
type ink [3]float64

// gamma relates the values of a color code to light.
const gamma = 2.2

// inkOf returns the light of a hex color or a CSS color name.
func inkOf(color string) (ink, error) {
	code, err := geometry.MixColors(color, color, 0)
	if err != nil {
		return ink{}, err
	}
	var v [3]int
	if _, err := fmt.Sscanf(code, "#%02x%02x%02x", &v[0], &v[1], &v[2]); err != nil {
		return ink{}, err
	}
	var c ink
	for i := range c {
		c[i] = math.Pow(float64(v[i])/255, gamma)
	}
	return c, nil
}

func (c ink) String() string {
	var v [3]int
	for i := range c {
		v[i] = int(math.Round(255 * math.Pow(min(max(c[i], 0), 1), 1/gamma)))
	}
	return fmt.Sprintf("#%02x%02x%02x", v[0], v[1], v[2])
}

// mix returns the color that is the given share of the way from c to d.
func (c ink) mix(d ink, share float64) ink {
	for i := range c {
		c[i] += (d[i] - c[i]) * share
	}
	return c
}

// inks holds the colors of a picture.
type inks struct {
	base, accent, background ink
	// dead is the color of the traces without power.
	dead ink
	// strongest is white on a dark background and black on a light one.
	strongest ink
}

func newInks(o Options) (inks, error) {
	background := o.Background
	if background == "none" || background == "transparent" {
		// A picture without a background is meant for a dark one.
		background = "#0b0b16"
	}
	var c inks
	var err error
	if c.base, err = inkOf(o.BaseColor); err != nil {
		return c, fmt.Errorf("base color: %w", err)
	}
	if c.accent, err = inkOf(o.AccentColor); err != nil {
		return c, fmt.Errorf("accent color: %w", err)
	}
	if c.background, err = inkOf(background); err != nil {
		return c, fmt.Errorf("background: %w", err)
	}
	if c.dead, err = inkOf(cmp.Or(strings.TrimSpace(o.DeadColor), o.BaseColor)); err != nil {
		return c, fmt.Errorf("color without power: %w", err)
	}
	const light = 0.2
	if 0.21*c.background[0]+0.72*c.background[1]+0.07*c.background[2] < light {
		c.strongest = ink{1, 1, 1}
	}
	return c, nil
}

// blend returns the background with the given amounts of the base color and the accent color
// on top. An amount above 1 stands out more than the color itself.
func (c inks) blend(base, accent float64) string {
	mixed := c.background
	base, accent = c.shares(base, accent)
	for i := range mixed {
		mixed[i] += base*(c.base[i]-c.background[i]) + accent*(c.accent[i]-c.background[i])
	}
	return mixed.String()
}

// shares adapts two amounts to a light background. There, weak lines are hard to see, and a color
// that is stronger than itself is black.
func (c inks) shares(first, second float64) (float64, float64) {
	if c.dark() {
		return first, second
	}
	adapt := func(amount float64) float64 { return 1 - math.Pow(1-min(1, max(0, amount)), gamma) }
	first, second = adapt(first), adapt(second)
	total := max(1, first+second)
	return first / total, second / total
}

// dark reports whether the background is dark.
func (c inks) dark() bool { return c.strongest != ink{} }

// hot returns the accent color with a share of the strongest color, as in the middle of a flame.
func (c inks) hot(share float64) ink { return c.accent.mix(c.strongest, share) }

// faded returns a color with the given strength on the background.
func (c inks) faded(color ink, strength float64) string {
	strength, _ = c.shares(strength, 0)
	return c.background.mix(color, strength).String()
}

// level rounds a share, so that neighboring places on a line have the same color and the line
// needs fewer color stops.
func level(share float64) float64 {
	const levels = 24
	return math.Round(share*levels) / levels
}

// smooth rises from 0 at low to 1 at high, without corners.
func smooth(v, low, high float64) float64 {
	t := min(1, max(0, (v-low)/(high-low)))
	return t * t * (3 - 2*t)
}
