package genutil

import "fmt"

// LightPart is the brightness of one kind of part of a design. Name is what the
// error message calls it, as in "window" for "window light".
type LightPart struct {
	Name  string
	Value float64
}

// NormalizeLight checks the brightness of the parts of a design. light is the
// struct that the options of a generator hold, and parts lists its fields. The
// result is the zero L if light is the default one, so that the metadata of a
// design with the default light can leave it out.
func NormalizeLight[L comparable](light, defaults L, parts []LightPart) (L, error) {
	for _, part := range parts {
		// The negated comparison also rejects NaN.
		if !(0 <= part.Value && part.Value <= 1) {
			return light, fmt.Errorf("%s light must be between 0 and 1", part.Name)
		}
	}
	if light == defaults {
		var zero L
		return zero, nil
	}
	return light, nil
}

// LightOrDefault returns light, or defaults if light is the zero L. It reverses
// NormalizeLight.
func LightOrDefault[L comparable](light, defaults L) L {
	var zero L
	if light == zero {
		return defaults
	}
	return light
}
