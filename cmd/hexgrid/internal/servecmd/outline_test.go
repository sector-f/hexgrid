package servecmd

import (
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/generators/genopts"
)

// TestOutlineWidthsReachTheGenerators checks that the pages whose generators
// support an outline pass the outline widths of a request to the generator.
func TestOutlineWidthsReachTheGenerators(t *testing.T) {
	const body = `{"TopWidth": 7, "BottomWidth": 6, "Seed": "1", "SeedSet": true}`
	for name, canvas := range map[string]func() (genopts.Canvas, error){
		"truchet": func() (genopts.Canvas, error) {
			r, err := decodeTruchetRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"city": func() (genopts.Canvas, error) {
			r, err := decodeCityRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"kowloon": func() (genopts.Canvas, error) {
			r, err := decodeKowloonRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"rupture": func() (genopts.Canvas, error) {
			r, err := decodeRuptureRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"hardware": func() (genopts.Canvas, error) {
			r, err := decodeHardwareRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"void": func() (genopts.Canvas, error) {
			r, err := decodeVoidRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"containment": func() (genopts.Canvas, error) {
			r, err := decodeContainmentRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"collision": func() (genopts.Canvas, error) {
			r, err := decodeCollisionRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"console": func() (genopts.Canvas, error) {
			r, err := decodeConsoleRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"serpent": func() (genopts.Canvas, error) {
			r, err := decodeSerpentRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"core": func() (genopts.Canvas, error) {
			r, err := decodeCoreRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"breakout": func() (genopts.Canvas, error) {
			r, err := decodeBreakoutRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"stack": func() (genopts.Canvas, error) {
			r, err := decodeStackRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"district": func() (genopts.Canvas, error) {
			r, err := decodeDistrictRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"vault": func() (genopts.Canvas, error) {
			r, err := decodeVaultRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"virus": func() (genopts.Canvas, error) {
			r, err := decodeVirusRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"motherboard": func() (genopts.Canvas, error) {
			// The default contact rows are wider than the narrower edges.
			motherboardBody := strings.Replace(body, "{", `{"TopPowerSourceCount": 4, "BottomPowerSourceCount": 4, "ClusterCount": 4, `, 1)
			r, err := decodeMotherboardRequest(strings.NewReader(motherboardBody))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"pcb": func() (genopts.Canvas, error) {
			// The default contact rows are wider than the narrower edges.
			pcbBody := strings.Replace(body, "{", `{"TopPowerSourceCount": 4, "BottomPowerSourceCount": 4, `, 1)
			r, err := decodePCBRequest(strings.NewReader(pcbBody))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"landscape": func() (genopts.Canvas, error) {
			r, err := decodeLandscapeRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"dendrite": func() (genopts.Canvas, error) {
			r, err := decodeDendriteRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"fault": func() (genopts.Canvas, error) {
			r, err := decodeFaultRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"drainage": func() (genopts.Canvas, error) {
			r, err := decodeDrainageRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"sigil": func() (genopts.Canvas, error) {
			r, err := decodeSigilRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"circuit": func() (genopts.Canvas, error) {
			r, err := decodeCircuitRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"pulse": func() (genopts.Canvas, error) {
			r, err := decodePulseRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"contour": func() (genopts.Canvas, error) {
			r, err := decodeContourRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
		"hive": func() (genopts.Canvas, error) {
			r, err := decodeHiveRequest(strings.NewReader(body))
			if err != nil {
				return genopts.Canvas{}, err
			}
			o, err := r.options()
			return o.Canvas, err
		},
	} {
		c, err := canvas()
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if c.TopWidth != 7 || c.BottomWidth != 6 {
			t.Errorf("%s: outline widths = (%g, %g), want (7, 6)", name, c.TopWidth, c.BottomWidth)
		}
	}
}
