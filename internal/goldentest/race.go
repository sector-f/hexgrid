//go:build race

package goldentest

// RaceEnabled reports whether the test binary was built with the race detector.
// Tests use it to skip slow checks that gain nothing from the race detector.
const RaceEnabled = true
