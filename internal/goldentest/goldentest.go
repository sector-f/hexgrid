// Package goldentest compares generated output with golden files.
//
// A test binary that imports this package accepts the -update flag. When a test
// runs with -update, Assert rewrites the golden file instead of comparing it. For
// example, the following command regenerates the golden files of one package:
//
//	go test ./generators/pcb -run Golden -update
package goldentest

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

// maxReportedLines is the maximum number of differing lines that Assert reports.
const maxReportedLines = 10

// Assert compares got with the contents of the golden file at path.
//
// If the -update flag is set, Assert writes got to path and returns without
// comparing anything. Otherwise, Assert fails the test if the contents differ.
// In that case, Assert writes got to a file in os.TempDir() and reports the path
// of that file together with the first 10 lines that differ.
func Assert(t testing.TB, path string, got []byte) {
	t.Helper()

	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("create directory for golden file %s: %v", path, err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden file %s: %v", path, err)
		}
		return
	}

	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden file %s: %v", path, err)
	}
	if bytes.Equal(want, got) {
		return
	}

	gotPath := filepath.Join(os.TempDir(), gotFileName(path, t.Name()))
	var saved string
	if err := os.WriteFile(gotPath, got, 0o644); err != nil {
		saved = fmt.Sprintf("could not save the generated output: %v", err)
	} else {
		saved = fmt.Sprintf("generated output saved to %s", gotPath)
	}

	t.Fatalf("output does not match golden file %s\n%s\n%s\nTo accept the new output, rerun the test with -update.",
		path, saved, describeDiff(string(want), string(got)))
}

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// gotFileName returns the name of the temporary file that holds the generated
// output. The name contains both the golden file name and the test name, so that
// concurrent tests and subtests do not overwrite each other's files.
func gotFileName(path, testName string) string {
	name := unsafeFileChars.ReplaceAllString(filepath.Base(path)+"."+testName, "_")
	return "got-" + name
}

// describeDiff returns a report of the first maxReportedLines lines that differ
// between want and got. Each reported line shows the line number, the wanted
// text, and the generated text.
func describeDiff(want, got string) string {
	wantLines := strings.Split(want, "\n")
	gotLines := strings.Split(got, "\n")

	var b strings.Builder
	reported := 0
	total := max(len(wantLines), len(gotLines))
	for i := 0; i < total; i++ {
		w, wok := lineAt(wantLines, i)
		g, gok := lineAt(gotLines, i)
		if wok && gok && w == g {
			continue
		}
		if reported == maxReportedLines {
			b.WriteString("(more differing lines omitted)\n")
			break
		}
		reported++
		fmt.Fprintf(&b, "line %d:\n  want: %s\n  got:  %s\n", i+1, formatLine(w, wok), formatLine(g, gok))
	}
	if reported == 0 {
		return "the files contain the same lines but differ in line endings or in the final newline"
	}
	return strings.TrimRight(b.String(), "\n")
}

func lineAt(lines []string, i int) (string, bool) {
	if i < len(lines) {
		return lines[i], true
	}
	return "", false
}

func formatLine(line string, present bool) string {
	if !present {
		return "<missing>"
	}
	return fmt.Sprintf("%q", line)
}
