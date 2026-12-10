// Package genutil contains repository-internal plumbing that the generators share.
package genutil

import (
	"context"
	"errors"
	"fmt"
)

// RetryableError marks a failure that a different seed may avoid.
type RetryableError struct{ Err error }

func (e *RetryableError) Error() string { return e.Err.Error() }

// Unwrap returns the underlying error.
func (e *RetryableError) Unwrap() error { return e.Err }

// AttemptSeed returns master for attempt 0 and a SplitMix64-derived seed otherwise.
// The derived seeds are reproducible, so an explicit seed reproduces a whole
// sequence of attempts.
func AttemptSeed(master int64, attempt int) int64 {
	if attempt <= 0 {
		return master
	}
	value := uint64(master) + uint64(attempt)*0x9e3779b97f4a7c15
	value = (value ^ (value >> 30)) * 0xbf58476d1ce4e5b9
	value = (value ^ (value >> 27)) * 0x94d049bb133111eb
	value ^= value >> 31
	return int64(value)
}

// CheckContext returns nil if ctx is not done. Otherwise it returns an error that
// wraps ctx.Err().
func CheckContext(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("generation cancelled: %w", err)
	}
	return nil
}

// WithSeedAttempts calls build with successive attempt seeds until it succeeds or
// returns an error that is not a *RetryableError. It makes at most attempts calls,
// and it returns the zero value of T if it fails. It calls CheckContext before
// each attempt and returns that error if ctx is done.
func WithSeedAttempts[T any](ctx context.Context, attempts int, master int64, build func(seed int64) (T, error)) (T, error) {
	var zero T
	if attempts < 1 {
		return zero, fmt.Errorf("generation attempts must be at least 1")
	}

	var lastErr error
	var lastSeed int64
	for attempt := 0; attempt < attempts; attempt++ {
		if err := CheckContext(ctx); err != nil {
			return zero, err
		}
		seed := AttemptSeed(master, attempt)
		result, err := build(seed)
		if err == nil {
			return result, nil
		}
		var retryable *RetryableError
		if !errors.As(err, &retryable) {
			return zero, err
		}
		lastErr = err
		lastSeed = seed
	}

	return zero, fmt.Errorf(
		"generation failed after %d seed attempts (last seed %d): %w",
		attempts, lastSeed, lastErr,
	)
}
