// Package svgtest checks that generated SVG output is well-formed.
package svgtest

import (
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
)

// Document holds the facts about a parsed SVG document that tests commonly
// inspect.
type Document struct {
	// Texts holds the character data of every <text> element, in document order.
	Texts []string
}

// CheckWellFormed parses svg with encoding/xml and returns a Document that
// describes it.
//
// CheckWellFormed fails the test if the SVG cannot be parsed, or if any id
// attribute value appears more than once.
func CheckWellFormed(t testing.TB, svg string) Document {
	t.Helper()

	var (
		doc       Document
		seenIDs   = make(map[string]bool)
		textBuf   strings.Builder
		textDepth int
		reported  = make(map[string]bool)
	)

	decoder := xml.NewDecoder(strings.NewReader(svg))
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("SVG is not well-formed XML: %v", err)
			return doc
		}

		switch tok := token.(type) {
		case xml.StartElement:
			for _, attr := range tok.Attr {
				if attr.Name.Local != "id" || attr.Name.Space != "" {
					continue
				}
				if seenIDs[attr.Value] && !reported[attr.Value] {
					reported[attr.Value] = true
					t.Errorf("SVG contains the id %q more than once", attr.Value)
				}
				seenIDs[attr.Value] = true
			}
			if tok.Name.Local == "text" {
				if textDepth == 0 {
					textBuf.Reset()
				}
				textDepth++
			}
		case xml.CharData:
			if textDepth > 0 {
				textBuf.Write(tok)
			}
		case xml.EndElement:
			if tok.Name.Local == "text" && textDepth > 0 {
				textDepth--
				if textDepth == 0 {
					doc.Texts = append(doc.Texts, textBuf.String())
				}
			}
		}
	}
	return doc
}
