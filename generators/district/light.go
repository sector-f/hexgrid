package district

import (
	"math/rand"

	"github.com/sector-f/hexgrid/internal/genutil"
)

// Light holds how bright the parts of the city are. Each value is from 0, for a part
// that gives off no light, to 1, for a part that is fully lit. The districts and the
// buildings also differ in brightness, which the seed chooses.
type Light struct {
	// Borders is the brightness of the borders between the districts, and Junctions is
	// the brightness of the components on them.
	Borders, Junctions float64
	// Landmarks is the brightness of the large buildings: the landmark of a hub
	// district, the plants of an industrial district, and the monument of a park.
	// Buildings is the brightness of the other buildings.
	Landmarks, Buildings float64
	// Avenues is the brightness of the streets with two or three traces, and Streets is
	// the brightness of the streets and trails with one trace.
	Avenues, Streets float64
	// Nodes is the brightness of the small components where streets meet or start.
	Nodes float64
	// Tiles is the brightness of the tiles. It has an effect only if BackgroundTiles is
	// BackgroundTilesShield or BackgroundTilesHolo, because the other tiles give off
	// no light.
	Tiles float64
}

// DefaultLight returns the default brightness of the parts of the city.
func DefaultLight() Light {
	return Light{Borders: 1, Junctions: 1, Landmarks: 1, Buildings: 0.8, Avenues: 0.8, Streets: 0.4, Nodes: 0.5, Tiles: 0.35}
}

// normalize checks l, and it replaces the default light with the zero Light.
func (l Light) normalize() (Light, error) {
	return genutil.NormalizeLight(l, DefaultLight(), []genutil.LightPart{
		{Name: "border", Value: l.Borders},
		{Name: "junction", Value: l.Junctions},
		{Name: "landmark", Value: l.Landmarks},
		{Name: "building", Value: l.Buildings},
		{Name: "avenue", Value: l.Avenues},
		{Name: "street", Value: l.Streets},
		{Name: "node", Value: l.Nodes},
		{Name: "tile", Value: l.Tiles},
	})
}

// orDefault returns l, or the default light if l is the zero Light.
func (l Light) orDefault() Light { return genutil.LightOrDefault(l, DefaultLight()) }

const (
	// minDistrictLight is the brightness of the darkest district.
	minDistrictLight = 0.6
	// minBuildingLight is the brightness of the darkest building, relative to the
	// other buildings of its district.
	minBuildingLight = 0.3
)

// lights chooses how bright the buildings and streets are. It has its own random
// numbers, so that it does not affect the layout.
type lights struct {
	Light
	rng *rand.Rand
	// district is the brightness of the district that the builder fills.
	district float64
}

func newLights(l Light, rng *rand.Rand) *lights {
	return &lights{Light: l.orDefault(), rng: rng, district: 1}
}

// between returns a random brightness of at least least.
func (l *lights) between(least float64) float64 { return least + (1-least)*l.rng.Float64() }

// startDistrict chooses the brightness of the next district.
func (l *lights) startDistrict() { l.district = l.between(minDistrictLight) }

// landmark returns how bright a large building is.
func (l *lights) landmark() float64 { return l.Landmarks * l.district }

// building returns how bright an ordinary building is. Each building has a brightness
// of its own.
func (l *lights) building() float64 { return l.Buildings * l.district * l.between(minBuildingLight) }

// node returns how bright a component is where streets meet or start.
func (l *lights) node() float64 { return l.Nodes * l.district }

// street returns how bright a street with the given number of traces is.
func (l *lights) street(lines int) float64 {
	if lines > 1 {
		return l.Avenues * l.district
	}
	return l.Streets * l.district
}
