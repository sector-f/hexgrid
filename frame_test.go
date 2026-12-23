package hexgrid

import (
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
)

func frameTestScene(labels ...FrameLabel) Scene {
	o := DefaultOptions()
	o.Width, o.Height = 10, 8
	return Scene{
		Options: o,
		Layers: []Layer{{Name: "base", Components: []GridComponent{
			{Position: GridPosition{Q: 0, R: 0}, Style: ComponentStyleSingle},
			{Position: GridPosition{Q: 3, R: 0}, Style: ComponentStyleSingle},
			{Position: GridPosition{Q: 0, R: 3}, Style: ComponentStyleSingle, Hidden: true},
		}, Traces: []GridTrace{{Start: GridPosition{Q: 0, R: 0}, Path: []GridPosition{{Q: 3, R: 0}}, Lines: 1, HideTerminal: true}}}},
		Frame: Frame{Style: FrameStyleSchematic, Color: "#ffffff", AccentColor: "#ff0000", Labels: labels, Fields: []FrameField{
			{Role: geometry.FrameRoleTitle, Name: "TITLE", Text: "TEST"},
			{Role: geometry.FrameRoleFact, Name: "HOSTS", Text: "2"},
			{Role: geometry.FrameRoleFact, Name: "PARTS", Measure: MeasureParts},
			{Role: geometry.FrameRoleDetail, Name: "SHEET", Measure: MeasureSheet},
		}},
	}
}

func TestFrameLabelsReplaceHideAndAddFields(t *testing.T) {
	visual, err := BuildGeometry(frameTestScene(
		FrameLabel{Name: " hosts ", Text: "many"}, FrameLabel{Name: "SHEET"}, FrameLabel{Name: "client", Text: "Acme"},
	))
	if err != nil {
		t.Fatal(err)
	}
	want := []geometry.FrameField{
		{Role: geometry.FrameRoleTitle, Name: "TITLE", Text: "TEST", Automatic: "TEST"},
		{Role: geometry.FrameRoleFact, Name: "HOSTS", Text: "many", Automatic: "2"},
		{Role: geometry.FrameRoleFact, Name: "PARTS", Text: "2", Automatic: "2"},
		{Role: geometry.FrameRoleDetail, Name: "SHEET", Text: "", Automatic: "10×8 IN"},
		{Role: geometry.FrameRoleFact, Name: "CLIENT", Text: "Acme"},
	}
	if len(visual.Frame.Fields) != len(want) {
		t.Fatalf("fields = %+v, want %+v", visual.Frame.Fields, want)
	}
	for i := range want {
		if visual.Frame.Fields[i] != want[i] {
			t.Errorf("field %d = %+v, want %+v", i, visual.Frame.Fields[i], want[i])
		}
	}
}

func TestFrameRejectsInvalidSettings(t *testing.T) {
	many := make([]FrameLabel, 8)
	for i := range many {
		many[i] = FrameLabel{Name: string(rune('A' + i)), Text: "x"}
	}
	for _, test := range []struct {
		name   string
		change func(*Scene)
		want   string
	}{
		{"style", func(s *Scene) { s.Frame.Style = "gilded" }, "unknown frame"},
		{"color", func(s *Scene) { s.Frame.Color = `"/>` }, "frame color"},
		{"outline", func(s *Scene) { s.Options.Outline.TopWidth = 5 }, "narrower"},
		{"wear", func(s *Scene) { s.Wear.Amount = 2 }, "wear"},
		{"no name", func(s *Scene) { s.Frame.Labels = []FrameLabel{{Text: "x"}} }, "needs a name"},
		{"same name", func(s *Scene) { s.Frame.Labels = []FrameLabel{{Name: "a"}, {Name: "A"}} }, "more than one"},
		{"long text", func(s *Scene) { s.Frame.Labels = []FrameLabel{{Name: "a", Text: strings.Repeat("x", 61)}} }, "longer than"},
		{"control character", func(s *Scene) { s.Frame.Labels = []FrameLabel{{Name: "a", Text: "\x01"}} }, "cannot be drawn"},
		{"control character in a field", func(s *Scene) { s.Frame.Fields[1].Text = "\x01" }, "cannot be drawn"},
		{"too many facts", func(s *Scene) { s.Frame.Labels = many }, "room for 8 facts"},
	} {
		scene := frameTestScene()
		test.change(&scene)
		if _, err := Render(scene); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%s: error = %v, want one about %q", test.name, err, test.want)
		}
	}
}

// TestFrameOnlyMovesTheDesign checks that the SVG draws the same design with and
// without a frame.
func TestFrameOnlyMovesTheDesign(t *testing.T) {
	plain := frameTestScene()
	plain.Frame.Style = ""
	design := func(scene Scene) string {
		svg, err := Render(scene)
		if err != nil {
			t.Fatal(err)
		}
		start := strings.Index(svg, `<g id="base-traces"`)
		end := strings.Index(svg, `<g id="base-terminal-pads"`)
		return svg[start:end]
	}
	if design(plain) != design(frameTestScene()) {
		t.Error("the frame changes the design")
	}
}
