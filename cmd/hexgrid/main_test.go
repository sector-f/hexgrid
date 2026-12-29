package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/svgtest"
)

// execute runs a new hexgrid command tree with args.
func execute(args ...string) (stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	root := newRootCommand()
	// Cobra reads os.Args when the argument slice is nil, so this copy is never nil.
	root.SetArgs(append([]string{}, args...))
	root.SetOut(&out)
	root.SetErr(&errOut)
	err = root.Execute()
	return out.String(), errOut.String(), err
}

func TestGeneratorSubcommandsWriteSVG(t *testing.T) {
	for _, subcommand := range []string{"circuit", "pcb", "motherboard", "breakout", "district", "city", "kowloon", "console", "stack", "hardware", "truchet", "drainage", "dendrite", "vault", "sigil", "core", "serpent", "hive", "contour", "landscape", "fault", "rupture", "containment", "void", "collision", "pulse", "virus"} {
		t.Run(subcommand, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "out.svg")
			_, stderr, err := execute(subcommand, "--seed=42", "--output", path)
			if err != nil {
				t.Fatal(err)
			}
			if stderr != "" {
				t.Errorf("stderr = %q, want nothing", stderr)
			}
			svg, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			svgtest.CheckWellFormed(t, string(svg))
		})
	}
}

func TestCircuitWarnsWhenNoBundlesFit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.svg")
	_, stderr, err := execute("circuit", "--component-count=1", "--seed=42", "--output", path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr, "no bundles fit") {
		t.Errorf("stderr = %q, want the warning about bundles", stderr)
	}
}

func TestRootCommandPrintsUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"-h"}, {"--help"}} {
		stdout, _, err := execute(args...)
		if err != nil {
			t.Fatalf("%q: %v", args, err)
		}
		for _, want := range []string{"Usage:", "circuit", "pcb", "motherboard", "breakout", "district", "city", "kowloon", "console", "stack", "hardware", "truchet", "drainage", "dendrite", "vault", "sigil", "core", "serpent", "hive", "contour", "landscape", "fault", "rupture", "containment", "void", "collision", "pulse", "virus", "screen", "serve"} {
			if !strings.Contains(stdout, want) {
				t.Errorf("%q: usage text is missing %q:\n%s", args, want, stdout)
			}
		}
		if strings.Contains(stdout, "completion") {
			t.Errorf("%q: usage text lists a completion subcommand:\n%s", args, stdout)
		}
	}
}

func TestExecuteRejectsInvalidCommandLines(t *testing.T) {
	for _, args := range [][]string{
		{"unknown"},
		{"circuit", "extra"},
		{"pcb", "extra"},
		{"district", "extra"},
		{"city", "extra"},
		{"truchet", "extra"},
		{"drainage", "extra"},
		{"dendrite", "extra"},
		{"vault", "extra"},
		{"sigil", "extra"},
		{"hive", "extra"},
		{"contour", "extra"},
		{"landscape", "extra"},
		{"fault", "extra"},
		{"pulse", "extra"},
		{"motherboard", "extra"},
		{"virus", "extra"},
		{"serve", "extra"},
		{"circuit", "--unknown-flag"},
		{"circuit", "--width=-1"},
		{"pcb", "--width=-1"},
		{"motherboard", "--width=-1"},
		{"motherboard", "--cluster-count=0"},
		{"motherboard", "--component-min-size=0"},
		{"district", "--width=-1"},
		{"kowloon", "extra"},
		{"kowloon", "--width=-1"},
		{"kowloon", "--place=beach"},
		{"kowloon", "--words=R2D2"},
		{"rupture", "extra"},
		{"rupture", "--width=-1"},
		{"rupture", "--kind=crack"},
		{"rupture", "--count=9"},
		{"containment", "extra"},
		{"hardware", "extra"},
		{"hardware", "--image=cat"},
		{"void", "extra"},
		{"void", "--width=-1"},
		{"void", "--kind=cat"},
		{"void", "--shape=cat"},
		{"containment", "--width=-1"},
		{"containment", "--orientation=pointy"},
		{"containment", "--specimen=cat"},
		{"collision", "extra"},
		{"collision", "--width=-1"},
		{"collision", "--jets=4"},
		{"city", "--width=-1"},
		{"city", "--layout=tower"},
		{"console", "extra"},
		{"console", "--width=-1"},
		{"console", "--arrangement=desk"},
		{"serpent", "extra"},
		{"serpent", "--width=-1"},
		{"serpent", "--head=cat"},
		{"core", "extra"},
		{"core", "--width=-1"},
		{"core", "--shape=square"},
		{"breakout", "extra"},
		{"breakout", "--width=-1"},
		{"breakout", "--wander=2"},
		{"stack", "extra"},
		{"stack", "--width=-1"},
		{"stack", "--structure=heap"},
		{"district", "--seed=abc"},
		{"truchet", "--width=-1"},
		{"truchet", "--max-lines=4"},
		{"drainage", "--width=-1"},
		{"drainage", "--outlet-edge=middle"},
		{"dendrite", "--width=-1"},
		{"dendrite", "--growth=crystal"},
		{"vault", "--width=-1"},
		{"vault", "--walls=9"},
		{"fault", "--width=-1"},
		{"fault", "--trunk-lines=4"},
		{"fault", "--buckle-probability=2"},
		{"pulse", "--width=-1"},
		{"pulse", "--ring-spacing=1"},
		{"pulse", "--accent-lines=4"},
		{"pulse", "--junction-scale=0"},
		{"virus", "--width=-1"},
		{"virus", "--subnets=0"},
		{"virus", "--iot-reduction=2"},
		{"virus", "--steps=-1"},
		{"sigil", "--width=-1"},
		{"sigil", "--symmetry=d4"},
		{"hive", "--width=-1"},
		{"hive", "--cluster-count=17"},
		{"contour", "--width=-1"},
		{"contour", "--land-style=relief"},
		{"landscape", "--width=-1"},
		{"landscape", "--sky-color=blue"},
	} {
		stdout, stderr, err := execute(args...)
		if err == nil {
			t.Errorf("%q: expected an error", args)
			continue
		}
		if !strings.Contains(stderr, err.Error()) {
			t.Errorf("%q: stderr %q does not contain the error %q", args, stderr, err)
		}
		if strings.Contains(stdout+stderr, "Flags:") {
			t.Errorf("%q: the command printed its flag list:\n%s%s", args, stdout, stderr)
		}
	}
}

func TestSubcommandReportsFileErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "out.svg")
	if _, _, err := execute("pcb", "--seed=42", "--output", path); err == nil {
		t.Fatal("expected an error")
	}
}
