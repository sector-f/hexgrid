package core

import (
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// Light holds how bright the parts of a core and its wiring are. Each value is from
// 0, for a part that gives off no light, to 1, for a part that is fully lit. The
// wires, the parts of the core, and its cells also differ in brightness, which the
// seed chooses.
type Light struct {
	// Signals is the brightness of the wires that carry a signal, with their pads.
	Signals float64
	// Wires is the brightness of the other wires.
	Wires float64
	// Pads is the brightness of the pins and pads of the other wires.
	Pads float64
	// Hot is the brightness of the parts of the core in the accent color.
	Hot float64
	// Warm is the brightness of the parts of the core in the base color.
	Warm float64
	// Cold is the brightness of the parts of the core in the darker shade.
	Cold float64
	// Edges is the brightness of the line around the core and of the rim.
	Edges float64
	// Tiles is the brightness of the tiles behind the core. The tiles behind the
	// wires are darker. It has an effect only if BackgroundTiles is
	// BackgroundTilesShield or BackgroundTilesHolo, because the other tiles give off
	// no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of a core.
func DefaultLight() Light {
	return Light{Signals: 1, Wires: 0.3, Pads: 0.5, Hot: 0.7, Warm: 0.45, Cold: 0.15, Edges: 0.6, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "signal", Value: l.Signals},
		{Name: "wire", Value: l.Wires},
		{Name: "pad", Value: l.Pads},
		{Name: "hot", Value: l.Hot},
		{Name: "warm", Value: l.Warm},
		{Name: "cold", Value: l.Cold},
		{Name: "edge", Value: l.Edges},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

const (
	// weakShare is the share of the wires without a signal that are almost dark.
	weakShare = 0.12
	// weakLight is the brightness of these wires.
	weakLight = 0.35
	// minWireLight, minPartLight, and minCellLight are the brightness of the darkest
	// of the other wires, of the darkest part of a core with several parts, and of
	// the darkest cell of a part.
	minWireLight = 0.65
	minPartLight = 0.7
	minCellLight = 0.75
	// wiringTiles is the brightness of the tiles behind the wires, relative to the
	// ones behind the core.
	wiringTiles = 0.3
)

// lights chooses how bright the parts of a design are.
type lights struct {
	Light
	rng *rand.Rand
	// part is the brightness of the part of the core that is being drawn.
	part float64
}

func newLights(l Light, rng *rand.Rand) *lights {
	return &lights{Light: l.orDefault(), rng: rng, part: 1}
}

// between returns a random brightness of at least least.
func (l *lights) between(least float64) float64 { return least + (1-least)*l.rng.Float64() }

// wire returns how bright the line and the pads of a wire are.
func (l *lights) wire(lit bool) (line, pads float64) {
	// Every wire uses two numbers, so that they do not depend on each other.
	own, weak := l.between(minWireLight), l.rng.Float64() < weakShare
	if lit {
		return l.Signals * own, l.Signals * own
	}
	if weak {
		own = weakLight
	}
	return l.Wires * own, l.Pads * own
}

// core returns how bright what a part of the core shows on a layer is.
func (l *lights) core(layer int) float64 {
	return [layerCount]float64{dimLayer: l.Cold, baseLayer: l.Warm, accentLayer: l.Hot}[layer] * l.part
}

// cell returns the same for one cell, which has a brightness of its own.
func (l *lights) cell(layer int) float64 { return l.core(layer) * l.between(minCellLight) }
