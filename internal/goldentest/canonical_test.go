package goldentest

import (
	"strings"
	"testing"
)

// metadataSVG returns an SVG whose <metadata> element holds the escaped form of
// metadata, in the same way that the renderer writes it.
func metadataSVG(escapedMetadata string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg"><metadata id="hexgrid-generation">` +
		escapedMetadata + `</metadata><g stroke="#20C4B0"></g></svg>`
}

func TestCanonicalSVGIgnoresKeyOrder(t *testing.T) {
	first := metadataSVG(`{&#34;generator&#34;:&#34;truchet&#34;,&#34;options&#34;:{&#34;Width&#34;:10,&#34;BaseColor&#34;:&#34;#20C4B0&#34;,&#34;Height&#34;:8}}`)
	second := metadataSVG(`{&#34;options&#34;:{&#34;Height&#34;:8,&#34;Width&#34;:10,&#34;BaseColor&#34;:&#34;#20C4B0&#34;},&#34;generator&#34;:&#34;truchet&#34;}`)

	got1 := string(CanonicalSVG(t, first))
	got2 := string(CanonicalSVG(t, second))
	if got1 != got2 {
		t.Fatalf("SVGs that differ only in key order have different canonical forms:\n%s\n%s", got1, got2)
	}
	want := metadataSVG(`{&#34;generator&#34;:&#34;truchet&#34;,&#34;options&#34;:{&#34;BaseColor&#34;:&#34;#20C4B0&#34;,&#34;Height&#34;:8,&#34;Width&#34;:10}}`)
	if got1 != want {
		t.Fatalf("canonical SVG:\n got: %s\nwant: %s", got1, want)
	}
}

func TestCanonicalSVGWithoutMetadata(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><g></g></svg>`
	if got := string(CanonicalSVG(t, svg)); got != svg {
		t.Fatalf("CanonicalSVG changed an SVG without metadata:\n got: %s\nwant: %s", got, svg)
	}
}

func TestCanonicalSVGKeepsLargeSeeds(t *testing.T) {
	// 2^53 + 1 cannot be represented exactly as a float64.
	svg := metadataSVG(`{&#34;seed&#34;:9007199254740993,&#34;algorithmVersion&#34;:2}`)
	got := string(CanonicalSVG(t, svg))
	if !strings.Contains(got, `&#34;seed&#34;:9007199254740993}`) {
		t.Fatalf("CanonicalSVG changed the digits of a large seed: %s", got)
	}
}

func TestCanonicalSVGRejectsInvalidMetadata(t *testing.T) {
	for _, metadata := range []string{
		`not json`,
		`{&#34;seed&#34;:1} {&#34;seed&#34;:2}`,
	} {
		f := &fakeT{}
		f.run(func() { CanonicalSVG(f, metadataSVG(metadata)) })
		if !f.failed {
			t.Errorf("CanonicalSVG accepted the metadata %q", metadata)
		}
	}

	f := &fakeT{}
	f.run(func() { CanonicalSVG(f, `<svg><metadata id="hexgrid-generation">{}</svg>`) })
	if !f.failed {
		t.Error("CanonicalSVG accepted a <metadata> element without an end tag")
	}
}
