package pcb

import "testing"

func TestValidate(t *testing.T) {
	if err := DefaultOptions().Validate(); err != nil {
		t.Errorf("the default options are invalid: %v", err)
	}
	opts := DefaultOptions()
	opts.Width = 0
	if err := opts.Validate(); err == nil {
		t.Error("expected a zero width to be rejected")
	}
}

func TestValidateAcceptsOnlyThePointyOrientation(t *testing.T) {
	opts := DefaultOptions()
	opts.Orientation = "flat"
	if err := opts.Validate(); err == nil {
		t.Error("expected the flat orientation to be rejected")
	}

	opts.Orientation = ""
	o, err := normalizeOptions(opts)
	if err != nil {
		t.Fatal(err)
	}
	if o.Orientation != "pointy" {
		t.Errorf("an empty orientation normalizes to %q, want pointy", o.Orientation)
	}
}
