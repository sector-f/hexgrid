package goldentest

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

const (
	metadataStartTag = "<metadata"
	metadataEndTag   = "</metadata>"
)

// CanonicalSVG returns svg with the JSON in its <metadata> element rewritten in
// a canonical form, in which the keys of every object are sorted. The
// generators store their options as JSON in that element, and encoding/json
// writes the fields of a struct in the order in which the struct declares them.
// The canonical form lets a golden file stay the same when the fields of a
// generator's Options are reordered or moved into an embedded struct. Numbers
// keep their exact digits, so a large seed does not lose precision.
//
// CanonicalSVG returns svg unchanged if svg has no <metadata> element. It fails
// the test if the element has no end tag or does not hold exactly one JSON
// value.
func CanonicalSVG(t testing.TB, svg string) []byte {
	t.Helper()

	start := strings.Index(svg, metadataStartTag)
	if start < 0 {
		return []byte(svg)
	}
	length := strings.Index(svg[start:], metadataEndTag)
	if length < 0 {
		t.Fatalf("the <metadata> element has no end tag")
	}
	end := start + length + len(metadataEndTag)
	element := svg[start:end]
	startTag := element[:strings.Index(element, ">")+1]

	var metadata struct {
		Text string `xml:",chardata"`
	}
	if err := xml.Unmarshal([]byte(element), &metadata); err != nil {
		t.Fatalf("decode the <metadata> element: %v", err)
	}
	canonical, err := canonicalJSON(metadata.Text)
	if err != nil {
		t.Fatalf("decode the JSON in the <metadata> element: %v", err)
	}

	var result bytes.Buffer
	result.WriteString(svg[:start])
	result.WriteString(startTag)
	// EscapeText fails only if the writer fails, and a bytes.Buffer never does.
	_ = xml.EscapeText(&result, canonical)
	result.WriteString(metadataEndTag)
	result.WriteString(svg[end:])
	return result.Bytes()
}

// canonicalJSON decodes the single JSON value in text and encodes it again.
// json.Marshal sorts the keys of a map, so the result has the keys of every
// object in sorted order. The decoder keeps each number as a json.Number, which
// json.Marshal writes with the same digits.
func canonicalJSON(text string) ([]byte, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("the text continues after the first JSON value")
	}
	return json.Marshal(value)
}
