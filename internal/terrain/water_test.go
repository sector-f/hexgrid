package terrain

import (
	"math/rand"
	"testing"
)

// basinMap returns a 6 by 5 heightmap with one pixel per unit. The pixel at
// (2, 2) lies in a basin of two pixels, whose rim is lowest at 0.6 where it
// meets the pixel at (4, 2). The left column lies at sea level.
func basinMap() *Heightmap {
	return &Heightmap{w: 6, h: 5, resolution: 1, v: []float64{
		0.1, 0.9, 0.9, 0.9, 0.9, 0.9,
		0.1, 0.9, 0.9, 0.9, 0.9, 0.9,
		0.1, 0.9, 0.2, 0.3, 0.6, 0.5,
		0.1, 0.9, 0.9, 0.9, 0.9, 0.9,
		0.1, 0.9, 0.9, 0.9, 0.9, 0.9,
	}}
}

func TestWaterLevelsFillBasinsToTheirRims(t *testing.T) {
	m := basinMap()
	water := m.WaterLevels(0.1, 2)
	for i, level := range water.v {
		want := 0.1
		if i == 2*6+2 || i == 2*6+3 {
			want = 0.6
		}
		if level != want {
			t.Errorf("water level at (%d, %d) = %g, want %g", i%6, i/6, level, want)
		}
	}
}

func TestWaterLevelsLeaveSmallBasinsDry(t *testing.T) {
	m := basinMap()
	water := m.WaterLevels(0.1, 3)
	for i, level := range water.v {
		if level != 0.1 {
			t.Errorf("water level at (%d, %d) = %g, want the sea level 0.1", i%6, i/6, level)
		}
	}
}

func TestQuantile(t *testing.T) {
	m := &Heightmap{w: 5, h: 1, resolution: 1, v: []float64{0.4, 0, 1, 0.2, 0.6}}
	for _, tt := range []struct{ fraction, want float64 }{{0, 0}, {0.5, 0.4}, {0.75, 0.6}, {1, 1}} {
		if got := m.Quantile(tt.fraction); got != tt.want {
			t.Errorf("Quantile(%g) = %g, want %g", tt.fraction, got, tt.want)
		}
	}
}

// TestIslandSinksTheEdges checks that every pixel on the edges of an island
// lies under the sea, even if the sea covers only 1% of the terrain.
func TestIslandSinksTheEdges(t *testing.T) {
	for seed := range int64(3) {
		o := Options{Width: 20, Height: 20, Resolution: 4, FeatureSize: 8, Mountains: 0.9, Warp: 0.4, Erosion: 1, WaterFraction: 0.01, Island: 1}
		m, err := New(t.Context(), o, rand.New(rand.NewSource(seed)))
		if err != nil {
			t.Fatal(err)
		}
		seaLevel := m.Quantile(o.WaterFraction)
		edge, wet := 0, 0
		for i, height := range m.v {
			x, y := i%m.w, i/m.w
			if x == 0 || y == 0 || x == m.w-1 || y == m.h-1 {
				edge++
				if height <= seaLevel {
					wet++
				}
			}
		}
		if wet != edge {
			t.Errorf("seed %d: %d of the %d pixels on the edges lie under the sea, want all of them", seed, wet, edge)
		}
	}
}
