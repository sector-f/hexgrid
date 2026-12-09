package svgtest

import (
	"reflect"
	"strings"
	"testing"
)

// recordingTB records failures instead of failing the real test, so that the
// tests can check that CheckWellFormed reports a problem.
type recordingTB struct {
	testing.TB
	failed bool
	msg    string
}

func (r *recordingTB) Helper() {}

func (r *recordingTB) Errorf(format string, args ...any) {
	r.failed = true
	r.msg = format
}

func (r *recordingTB) Fatalf(format string, args ...any) {
	r.failed = true
	r.msg = format
}

func TestCheckWellFormedReturnsTexts(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><g id="a"><text x="1">R&amp;D &lt;x&gt;</text><text>two</text></g></svg>`
	doc := CheckWellFormed(t, svg)
	want := []string{"R&D <x>", "two"}
	if !reflect.DeepEqual(doc.Texts, want) {
		t.Fatalf("Texts = %q, want %q", doc.Texts, want)
	}
}

func TestCheckWellFormedRejectsMalformedXML(t *testing.T) {
	rec := &recordingTB{TB: t}
	CheckWellFormed(rec, `<svg><text>a & b</text></svg>`)
	if !rec.failed {
		t.Fatal("CheckWellFormed accepted an unescaped ampersand")
	}
}

func TestCheckWellFormedRejectsDuplicateIDs(t *testing.T) {
	rec := &recordingTB{TB: t}
	CheckWellFormed(rec, `<svg><g id="x"/><g id="x"/></svg>`)
	if !rec.failed || !strings.Contains(rec.msg, "more than once") {
		t.Fatalf("CheckWellFormed did not report a duplicate id (failed=%v, msg=%q)", rec.failed, rec.msg)
	}
}
