package goldentest

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeT records failures so that the tests can inspect them. Embedding
// testing.TB satisfies the interface's unexported method.
type fakeT struct {
	testing.TB
	failed bool
	msg    string
}

func (f *fakeT) Helper() {}

func (f *fakeT) Name() string { return "TestFake/sub case" }

func (f *fakeT) Fatalf(format string, args ...any) {
	f.failed = true
	f.msg = strings.TrimSpace(fmt.Sprintf(format, args...))
	panic(f)
}

// run executes fn and recovers from the panic that fakeT.Fatalf raises.
func (f *fakeT) run(fn func()) {
	defer func() {
		if r := recover(); r != nil && r != any(f) {
			panic(r)
		}
	}()
	fn()
}

func TestAssertMatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.svg")
	if err := os.WriteFile(path, []byte("one\ntwo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	Assert(t, path, []byte("one\ntwo\n"))
}

func TestAssertMismatchReportsLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.svg")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	f := &fakeT{TB: t}
	f.run(func() { Assert(f, path, []byte("one\nTWO\nthree\nfour\n")) })

	if !f.failed {
		t.Fatal("Assert did not fail on a mismatch")
	}
	for _, want := range []string{`line 2:`, `want: "two"`, `got:  "TWO"`, `line 4:`, `<missing>`, "got-a.svg.TestFake_sub_case"} {
		if !strings.Contains(f.msg, want) {
			t.Errorf("failure message does not contain %q:\n%s", want, f.msg)
		}
	}

	saved := filepath.Join(os.TempDir(), "got-a.svg.TestFake_sub_case")
	t.Cleanup(func() { os.Remove(saved) })
	data, err := os.ReadFile(saved)
	if err != nil {
		t.Fatalf("generated output was not saved: %v", err)
	}
	if string(data) != "one\nTWO\nthree\nfour\n" {
		t.Errorf("saved output = %q", data)
	}
}

func TestAssertLimitsReportedLines(t *testing.T) {
	var want, got strings.Builder
	for i := 0; i < 30; i++ {
		want.WriteString("a\n")
		got.WriteString("b\n")
	}
	path := filepath.Join(t.TempDir(), "many.svg")
	if err := os.WriteFile(path, []byte(want.String()), 0o644); err != nil {
		t.Fatal(err)
	}

	f := &fakeT{TB: t}
	f.run(func() { Assert(f, path, []byte(got.String())) })
	t.Cleanup(func() { os.Remove(filepath.Join(os.TempDir(), "got-many.svg.TestFake_sub_case")) })

	if c := strings.Count(f.msg, "want: "); c != maxReportedLines {
		t.Errorf("reported %d differing lines, want %d", c, maxReportedLines)
	}
}

func TestAssertUpdateWritesFile(t *testing.T) {
	old := *update
	*update = true
	t.Cleanup(func() { *update = old })

	path := filepath.Join(t.TempDir(), "nested", "new.svg")
	Assert(t, path, []byte("fresh\n"))

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "fresh\n" {
		t.Errorf("golden file = %q", data)
	}
}
