package sceneoutput

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/svgtest"
)

func TestWrite(t *testing.T) {
	dir := t.TempDir()
	path := func(name string) string { return filepath.Join(dir, name) }
	read := func(name string) string {
		t.Helper()
		data, err := os.ReadFile(path(name))
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	scene := hexgrid.Scene{Options: hexgrid.DefaultOptions(), Layers: []hexgrid.Layer{{
		Name: "base", Components: []hexgrid.GridComponent{{Style: hexgrid.ComponentStyleFilled, Dimming: 0.5}},
	}}}
	if err := (Files{Output: path("plain.svg")}).Write(scene, "test"); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 1 {
		t.Errorf("without a light output, the directory holds %d files (error %v), want 1", len(entries), err)
	}
	if err := (Files{Output: path("design.svg"), LightOutput: path("light.svg")}).Write(scene, "test"); err != nil {
		t.Fatal(err)
	}
	if read("plain.svg") != read("design.svg") {
		t.Error("the light output changes the design")
	}
	light := read("light.svg")
	svgtest.CheckWellFormed(t, light)
	if light == read("design.svg") || !strings.Contains(light, "fill:#000;stroke:none") {
		t.Error("the light output does not show the light on black")
	}
}

func TestValidate(t *testing.T) {
	for files, valid := range map[Files]bool{
		{Output: "a.svg"}:                       true,
		{Output: "a.svg", LightOutput: "b.svg"}: true,
		{}:                                      false,
		{Output: "a.svg", LightOutput: "./a.svg"}: false,
	} {
		if err := files.Validate(); (err == nil) != valid {
			t.Errorf("%+v gave the error %v", files, err)
		}
	}
}
