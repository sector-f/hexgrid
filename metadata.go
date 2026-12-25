package hexgrid

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/sector-f/hexgrid/geometry"
)

// GenerationMetadata records how a generator produced an SVG.
type GenerationMetadata struct {
	Generator        string          `json:"generator"` // "circuit" or "pcb"
	AlgorithmVersion int             `json:"algorithmVersion"`
	Seed             int64           `json:"seed"`    // the master seed actually used
	Options          json.RawMessage `json:"options"` // normalized options
	// Screen holds the settings with which the user viewed the design as a lit
	// screen, which are a JSON-encoded screen.Options. They do not change the SVG.
	// It is empty if the program that wrote the SVG has no such view.
	Screen json.RawMessage `json:"screen,omitempty"`
}

// ReadGenerationMetadata extracts and decodes the metadata element from an SVG.
// It returns an error if the SVG has no such element, or if the element does not
// hold a JSON-encoded GenerationMetadata.
func ReadGenerationMetadata(svg []byte) (GenerationMetadata, error) {
	decoder := xml.NewDecoder(bytes.NewReader(svg))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			return GenerationMetadata{}, fmt.Errorf("SVG has no metadata element with the ID %q", geometry.MetadataElementID)
		}
		if err != nil {
			return GenerationMetadata{}, fmt.Errorf("parse SVG: %w", err)
		}
		element, ok := token.(xml.StartElement)
		if !ok || !isGenerationMetadataElement(element) {
			continue
		}

		var content string
		if err := decoder.DecodeElement(&content, &element); err != nil {
			return GenerationMetadata{}, fmt.Errorf("parse SVG: %w", err)
		}
		var metadata GenerationMetadata
		if err := json.Unmarshal([]byte(content), &metadata); err != nil {
			return GenerationMetadata{}, fmt.Errorf("decode generation metadata: %w", err)
		}
		return metadata, nil
	}
}

func isGenerationMetadataElement(element xml.StartElement) bool {
	id := xml.Attr{Name: xml.Name{Local: "id"}, Value: geometry.MetadataElementID}
	return element.Name.Local == "metadata" && slices.Contains(element.Attr, id)
}
