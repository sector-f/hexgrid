package weblimit

import (
	"context"
	"math"
	"testing"
)

func TestCheckLatticeCells(t *testing.T) {
	// At this pitch, each lattice cell covers one square inch.
	pitch := math.Sqrt(2 / math.Sqrt(3))
	// A square canvas with this side holds MaxLatticeCells cells at that pitch.
	side := math.Sqrt(MaxLatticeCells)
	tests := []struct {
		name          string
		width, height float64
		pitch         float64
		wantError     bool
	}{
		{"default canvas", 10, 8, 0.5, false},
		{"just below the cell limit", side - 0.01, side, pitch, false},
		{"just above the cell limit", side + 0.01, side, pitch, true},
		// This canvas holds fewer than MaxLatticeCells cells, but the search
		// for them would examine about 8 billion positions.
		{"long, narrow canvas", 100, 0.01, 0.0022, true},
		{"pitch too small to square", 10, 8, 1e-200, true},
		{"zero pitch is left to validation", 10, 8, 0, false},
		{"negative pitch is left to validation", 10, 8, -1, false},
		{"negative width is left to validation", -1e9, 8, 0.5, false},
	}
	for _, tt := range tests {
		err := CheckLatticeCells(tt.width, tt.height, tt.pitch)
		if (err != nil) != tt.wantError {
			t.Errorf("%s: error = %v, want error = %t", tt.name, err, tt.wantError)
		}
	}
}

func TestSlots(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	slots := NewSlots(1)
	if !slots.Acquire(ctx) {
		t.Fatal("Acquire did not take a free slot")
	}
	if slots.Acquire(ctx) {
		t.Fatal("Acquire took a slot although none was free")
	}
	slots.Release()
	if !slots.Acquire(t.Context()) {
		t.Fatal("Acquire did not take the released slot")
	}
}
