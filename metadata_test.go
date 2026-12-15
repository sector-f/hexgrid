package hexgrid_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestRenderEscapesMetadataAndWritesItFirst(t *testing.T) {
	glowing := hexgrid.Layer{
		Name:           "base",
		GlowEnabled:    true,
		GlowBlurRadius: hexgrid.DefaultGlowBlurRadius,
		GlowOpacity:    hexgrid.DefaultGlowOpacity,
	}
	svg, err := hexgrid.Render(hexgrid.Scene{
		Options:  hexgrid.DefaultOptions(),
		Layers:   []hexgrid.Layer{glowing},
		Metadata: `a < b && "c" > 'd' </metadata>`,
	})
	if err != nil {
		t.Fatal(err)
	}
	svgtest.CheckWellFormed(t, svg)

	const want = `<metadata id="hexgrid-generation">a &lt; b &amp;&amp; &#34;c&#34; &gt; &#39;d&#39; &lt;/metadata&gt;</metadata>`
	_, afterRoot, found := strings.Cut(svg, `xmlns:xlink="http://www.w3.org/1999/xlink">`)
	if !found {
		t.Fatal("SVG has no root tag")
	}
	if !strings.HasPrefix(afterRoot, want+"<defs>") {
		t.Errorf("SVG does not continue with the escaped metadata and then <defs>; it continues with %.200q", afterRoot)
	}
}

func TestRenderOmitsEmptyMetadata(t *testing.T) {
	svg, err := hexgrid.Render(hexgrid.Scene{Options: hexgrid.DefaultOptions(), Layers: []hexgrid.Layer{{Name: "base"}}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(svg, "<metadata") {
		t.Error("SVG has a metadata element although the scene has no metadata")
	}
}

func TestReadGenerationMetadataRoundTrip(t *testing.T) {
	want := hexgrid.GenerationMetadata{
		Generator:        "circuit",
		AlgorithmVersion: 3,
		Seed:             -9223372036854775808,
		Options:          json.RawMessage(`{"LabelFont":"DejaVu Sans Mono"}`),
	}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	svg, err := hexgrid.Render(hexgrid.Scene{
		Options:  hexgrid.DefaultOptions(),
		Layers:   []hexgrid.Layer{{Name: "base"}},
		Metadata: string(encoded),
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := hexgrid.ReadGenerationMetadata([]byte(svg))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReadGenerationMetadata() = %+v, want %+v", got, want)
	}
}

func TestReadGenerationMetadataRejectsBadInput(t *testing.T) {
	for name, svg := range map[string]string{
		"no metadata element": `<svg></svg>`,
		"other metadata":      `<svg><metadata id="other">{}</metadata></svg>`,
		"content is not JSON": `<svg><metadata id="hexgrid-generation">seed</metadata></svg>`,
		"truncated document":  `<svg><metadata id="hexgrid-generation">{}`,
		"not an SVG document": `<`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := hexgrid.ReadGenerationMetadata([]byte(svg)); err == nil {
				t.Error("ReadGenerationMetadata() returned no error")
			}
		})
	}
}
