package genutil

import (
	"math"
	"testing"
)

func TestLight(t *testing.T) {
	type light struct{ A, B float64 }
	defaults := light{A: 1, B: 0.5}
	normalize := func(l light) (light, error) {
		return NormalizeLight(l, defaults, []LightPart{{"a", l.A}, {"b", l.B}})
	}
	for _, test := range []struct{ in, stored, used light }{
		{defaults, light{}, defaults},
		{light{}, light{}, defaults},
		{light{A: 1}, light{A: 1}, light{A: 1}},
	} {
		stored, err := normalize(test.in)
		if err != nil || stored != test.stored {
			t.Errorf("NormalizeLight(%v) = %v and the error %v, want %v", test.in, stored, err, test.stored)
		}
		if used := LightOrDefault(stored, defaults); used != test.used {
			t.Errorf("LightOrDefault(%v) = %v, want %v", stored, used, test.used)
		}
	}
	for _, value := range []float64{-0.1, 1.1, math.NaN()} {
		if _, err := normalize(light{B: value}); err == nil || err.Error() != "b light must be between 0 and 1" {
			t.Errorf("a light of %g gave the error %v", value, err)
		}
	}
}
