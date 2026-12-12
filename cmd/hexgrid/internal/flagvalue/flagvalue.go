// Package flagvalue parses the text values that the hexgrid subcommands and
// the web pages share, such as the value of --seed and comma-separated lists.
package flagvalue

import (
	"fmt"
	"strconv"
	"strings"
)

// RandomSeedText is the value of --seed that asks the generator to choose a seed.
const RandomSeedText = "random"

// ParseSeed parses the value of --seed. It returns nil for RandomSeedText.
func ParseSeed(value string) (*int64, error) {
	if value == RandomSeedText {
		return nil, nil
	}
	seed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("--seed must be an integer or '%s': %w", RandomSeedText, err)
	}
	return &seed, nil
}

// ParseFloatList parses comma-separated floating-point values without imposing
// domain-specific constraints. The generators validate what the values mean.
func ParseFloatList(value string) ([]float64, error) {
	parts := strings.Split(value, ",")
	values := make([]float64, len(parts))
	for i, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			return nil, fmt.Errorf("item %d is empty", i+1)
		}
		parsed, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return nil, fmt.Errorf("item %d (%q) is not a number: %w", i+1, part, err)
		}
		values[i] = parsed
	}
	return values, nil
}

// FormatFloatList serializes numbers as a comma-separated list suitable for a flag default.
func FormatFloatList(values []float64) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.FormatFloat(value, 'f', -1, 64)
	}
	return strings.Join(parts, ",")
}

// ParseWordList parses comma-separated words. It returns nil for an empty value, so
// that the generator uses its default word list.
func ParseWordList(value string) ([]string, error) {
	if value == "" {
		return nil, nil
	}
	words := strings.Split(value, ",")
	for i, word := range words {
		words[i] = strings.TrimSpace(word)
		if words[i] == "" {
			return nil, fmt.Errorf("item %d is empty", i+1)
		}
	}
	return words, nil
}
