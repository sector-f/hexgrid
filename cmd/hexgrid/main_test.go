package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sector-f/hexgrid/internal/svgtest"
)

// generate runs the subcommand with arguments and an output file in a temporary
// directory, and returns the parsed SVG.
func generate(t *testing.T, subcommand string, arguments ...string) svgtest.Document {
	t.Helper()
	path := filepath.Join(t.TempDir(), "out.svg")
	arguments = append([]string{subcommand, "-o", path}, arguments...)
	if err := run(arguments, io.Discard, io.Discard); err != nil {
		t.Fatalf("run(%q): %v", arguments, err)
	}
	svg, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return svgtest.CheckWellFormed(t, string(svg))
}

func TestRunWritesCircuitSVG(t *testing.T) {
	generate(t, "circuit", "--seed=42")
}

func TestRunWritesLabelledCircuitSVG(t *testing.T) {
	document := generate(t, "circuit", "--seed=42", "--show-labels", "--label-probability=1",
		"--label-font=DejaVu Sans Mono", "--label-words=R&D")
	if len(document.Texts) == 0 {
		t.Fatal("the SVG has no labels")
	}
	// Labels are numbered, so each one starts with the word.
	if slices.ContainsFunc(document.Texts, func(text string) bool { return !strings.HasPrefix(text, "R&D") }) {
		t.Errorf("labels = %q, want each to start with R&D", document.Texts)
	}
}

func TestRunWritesPCBSVG(t *testing.T) {
	generate(t, "pcb", "--seed=42", "--inter-cluster-traces", "--decorative-trace-count=5")
}

func TestRunPrintsUsage(t *testing.T) {
	for _, arguments := range [][]string{nil, {"-h"}, {"--help"}} {
		var stdout bytes.Buffer
		if err := run(arguments, &stdout, io.Discard); err != nil {
			t.Errorf("run(%q): %v", arguments, err)
		}
		for _, subcommand := range []string{"circuit", "pcb", "serve"} {
			if !strings.Contains(stdout.String(), subcommand) {
				t.Errorf("run(%q) did not list the %s subcommand", arguments, subcommand)
			}
		}
	}
}

func TestRunPrintsSubcommandHelp(t *testing.T) {
	for _, subcommand := range []string{"circuit", "pcb", "serve"} {
		var stderr bytes.Buffer
		if err := run([]string{subcommand, "--help"}, io.Discard, &stderr); err != nil {
			t.Errorf("%s --help: %v", subcommand, err)
		}
		if !strings.Contains(stderr.String(), "Usage: hexgrid "+subcommand) {
			t.Errorf("%s --help printed %q, want its usage", subcommand, stderr.String())
		}
	}
}

func TestRunRejectsInvalidArguments(t *testing.T) {
	for _, arguments := range [][]string{
		{"triangle"},
		{"serve", "extra-argument"},
		{"serve", "--addr=not an address"},
		{"circuit", "--no-such-flag"},
		{"pcb", "extra-argument"},
		{"pcb", "--width=0"},
	} {
		if err := run(arguments, io.Discard, io.Discard); err == nil {
			t.Errorf("run(%q) succeeded, want an error", arguments)
		}
	}
}

func TestRunReportsAFailedWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", "out.svg")
	err := run([]string{"circuit", "--seed=42", "-o", path}, io.Discard, io.Discard)
	if !errors.Is(err, errWriteOutput) {
		t.Errorf("error = %v, want errWriteOutput", err)
	}
}
