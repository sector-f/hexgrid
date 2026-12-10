package circuit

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
