package genutil

import (
	"encoding/json"
	"fmt"

	"github.com/sector-f/hexgrid"
)

// EncodeMetadata returns the text that a generator stores in
// hexgrid.Scene.Metadata, which is a JSON-encoded hexgrid.GenerationMetadata.
// The options must be normalized, and their seed must be the master seed.
func EncodeMetadata(generator string, algorithmVersion int, seed int64, options any) (string, error) {
	encodedOptions, err := json.Marshal(options)
	if err != nil {
		return "", fmt.Errorf("encode generation options: %w", err)
	}
	encoded, err := json.Marshal(hexgrid.GenerationMetadata{
		Generator:        generator,
		AlgorithmVersion: algorithmVersion,
		Seed:             seed,
		Options:          encodedOptions,
	})
	if err != nil {
		return "", fmt.Errorf("encode generation metadata: %w", err)
	}
	return string(encoded), nil
}
