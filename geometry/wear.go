package geometry

import (
	"fmt"
	"math"
	"math/rand"
	"strings"
)

// Wear makes the image look like an old print whose ink has chipped off. It
// removes parts of the design and of the frame, so that the background shows
// through. Its zero value removes nothing.
type Wear struct {
	// Amount is how much ink is missing, from 0 to 1. A larger amount keeps the
	// damage of a smaller one and adds to it.
	Amount float64
	// Seed selects where the damage is.
	Seed uint32
}

// Validate reports whether the amount is in its range.
func (w Wear) Validate() error {
	if math.IsNaN(w.Amount) || w.Amount < 0 || w.Amount > 1 {
		return fmt.Errorf("wear must be from 0 to 1")
	}
	return nil
}

const (
	wearMaskID = "wear-mask"
	// chipsPerUnit is the number of places in each square frame unit where a
	// chip can be missing, and maxChipPlaces bounds the total on a very long
	// canvas.
	chipsPerUnit  = 140
	maxChipPlaces = 200_000
	// maxScratches is the number of scratches at the largest amount.
	maxScratches = 40
	// wearStrength is the factor between the amount and the chance of a chip.
	wearStrength = 2.5
)

// wearDefinitions returns one <defs> element with the mask that removes the ink,
// or an empty string if nothing is worn. The chips are most frequent along two
// or three creases, where the print was folded, at the edges of the canvas, and
// in some worn spots.
func wearDefinitions(scene Scene) string {
	w := scene.Wear
	if w.Amount == 0 {
		return ""
	}
	// Every place draws the same random numbers whether its chip is missing or
	// not, so that the amount does not move the damage.
	rng := rand.New(rand.NewSource(int64(w.Seed)))
	u := frameUnit(scene.Width, scene.Height)
	width, height := scene.Width/u, scene.Height/u
	uniform := func(low, high float64) float64 { return low + (high-low)*rng.Float64() }

	creasesX, creasesY := []float64{width / 2}, []float64{height / 3, 2 * height / 3}
	if width > height {
		creasesX, creasesY = []float64{width / 3, 2 * width / 3}, []float64{height / 2}
	}
	type spot struct{ x, y, radius float64 }
	spots := make([]spot, 9)
	for i := range spots {
		spots[i] = spot{uniform(0, width), uniform(0, height), uniform(0.9, 2.6)}
	}

	unit := func(v float64) int { return int(math.Round(v * u * unitsPerInch)) }
	var chips strings.Builder
	for range min(int(width*height*chipsPerUnit), maxChipPlaces) {
		x, y := uniform(0, width), uniform(0, height)
		roll, size, turn, stretch := rng.Float64(), rng.NormFloat64(), uniform(0, 2*math.Pi), uniform(0.5, 1)
		var radii [7]float64
		for i := range radii {
			radii[i] = uniform(0.45, 1.1)
		}

		crease := math.Inf(1)
		for _, c := range creasesX {
			crease = min(crease, math.Abs(x-c))
		}
		for _, c := range creasesY {
			crease = min(crease, math.Abs(y-c))
		}
		edge := min(x, y, width-x, height-y)
		chance := 0.012 + 0.9*math.Exp(-crease*crease/0.005) + 0.12*math.Exp(-crease/0.35) + 0.35*math.Exp(-edge/0.35)
		for _, s := range spots {
			chance += 0.22 * math.Exp(-((x-s.x)*(x-s.x)+(y-s.y)*(y-s.y))/(s.radius*s.radius))
		}
		if roll >= chance*w.Amount*wearStrength {
			continue
		}

		radius := min(0.14, 0.03*math.Exp(0.6*size))
		if crease < 0.08 {
			radius *= 1.25
		}
		for i, r := range radii {
			a := 2 * math.Pi * float64(i) / float64(len(radii))
			along, across := radius*r*math.Cos(a), radius*r*stretch*math.Sin(a)
			command := "L"
			if i == 0 {
				command = "M"
			}
			fmt.Fprintf(&chips, "%s%d %d", command, unit(x+along*math.Cos(turn)-across*math.Sin(turn)), unit(y+along*math.Sin(turn)+across*math.Cos(turn)))
		}
		chips.WriteString("Z")
	}

	var scratches strings.Builder
	for i := range maxScratches {
		x, y := uniform(0, width), uniform(0, height)
		angle, length, stroke := 0.9+0.35*rng.NormFloat64(), uniform(1.5, 7), uniform(0.012, 0.032)
		dashes := [4]float64{uniform(0.3, 1.2), uniform(0.04, 0.3), uniform(0.08, 0.6), uniform(0.03, 0.18)}
		if float64(i) >= w.Amount*maxScratches {
			continue
		}
		fmt.Fprintf(&scratches, `<path d="M%d %dL%d %d" stroke-width="%d" stroke-dasharray="%d %d %d %d"/>`,
			unit(x), unit(y), unit(x+length*math.Cos(angle)), unit(y+length*math.Sin(angle)), max(unit(stroke), 1),
			unit(dashes[0]), unit(dashes[1]), unit(dashes[2]), unit(dashes[3]))
	}

	page := fmt.Sprintf(`x="0" y="0" width="%s" height="%s"`, formatFloat(scene.Width*unitsPerInch), formatFloat(scene.Height*unitsPerInch))
	return fmt.Sprintf(`<defs><mask id="%s" maskUnits="userSpaceOnUse" %s><rect %s fill="#fff"/><path d="%s" fill="#000"/><g stroke="#000">%s</g></mask></defs>`,
		wearMaskID, page, page, chips.String(), scratches.String())
}
