// Package weblimit bounds the cost of the generations that the web servers run.
package weblimit

import (
	"context"
	"fmt"
	"math"
	"time"
)

const (
	// Timeout is the longest time that a request may spend waiting for a
	// generation slot and then generating.
	Timeout = 30 * time.Second
	// MaxLatticeCells is the largest estimated number of lattice cells that a
	// request may ask for.
	MaxLatticeCells = 250_000
)

// CheckLatticeCells returns an error if a canvas of the given size holds more
// than about MaxLatticeCells lattice cells at the given pitch. All three values
// are in inches. It returns nil if pitch is not positive, and it leaves the
// rejection of such a pitch to the generator's validation.
func CheckLatticeCells(width, height, pitch float64) error {
	if pitch <= 0 {
		return nil
	}
	cells := width * height / (pitch * pitch * math.Sqrt(3) / 2)
	if cells > MaxLatticeCells {
		return fmt.Errorf("the canvas would hold about %.0f lattice cells, and the limit is %d; increase the pitch or reduce the canvas size", cells, MaxLatticeCells)
	}
	return nil
}

// Slots limits how many generations run at the same time. Its capacity is the
// number of slots.
type Slots chan struct{}

// NewSlots returns count free slots.
func NewSlots(count int) Slots { return make(Slots, count) }

// Acquire takes a slot, and the caller must call Release to free it. If a slot is
// free, Acquire takes it even when ctx is done. Otherwise, Acquire waits for a
// slot and returns false if ctx ends first.
func (s Slots) Acquire(ctx context.Context) bool {
	select {
	case s <- struct{}{}:
		return true
	default:
	}
	select {
	case s <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

// Release frees a slot that Acquire took.
func (s Slots) Release() { <-s }
