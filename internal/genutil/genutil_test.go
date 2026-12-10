package genutil

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
)

func TestAttemptSeed(t *testing.T) {
	// The derived values are part of what a seed reproduces, so they must not change.
	tests := []struct {
		master  int64
		attempt int
		want    int64
	}{
		{42, 0, 42},
		{42, 1, -4767286540954276203},
		{42, 2, 2949826092126892291},
		{-1, 3, 4048727598324417001},
		{math.MaxInt64, 1, 3055647633038352039},
	}
	for _, tt := range tests {
		if got := AttemptSeed(tt.master, tt.attempt); got != tt.want {
			t.Errorf("AttemptSeed(%d, %d) = %d, want %d", tt.master, tt.attempt, got, tt.want)
		}
	}
}

func TestWithSeedAttemptsRetriesRetryableErrors(t *testing.T) {
	var seen []int64
	got, err := WithSeedAttempts(t.Context(), 3, 42, func(seed int64) (string, error) {
		seen = append(seen, seed)
		if len(seen) < 3 {
			// A wrapped RetryableError is also retried.
			return "", fmt.Errorf("build: %w", &RetryableError{Err: errors.New("placement exhausted")})
		}
		return "result", nil
	})
	if err != nil {
		t.Fatalf("expected a later seed to succeed: %v", err)
	}
	if got != "result" {
		t.Errorf("result = %q, want %q", got, "result")
	}
	want := []int64{42, AttemptSeed(42, 1), AttemptSeed(42, 2)}
	if !slices.Equal(seen, want) {
		t.Errorf("attempt seeds = %v, want %v", seen, want)
	}
}

func TestWithSeedAttemptsDoesNotRetryPermanentErrors(t *testing.T) {
	calls := 0
	permanent := errors.New("invalid geometry")
	got, err := WithSeedAttempts(t.Context(), 4, 17, func(int64) (string, error) {
		calls++
		return "partial", permanent
	})
	if err != permanent {
		t.Errorf("error = %v, want the original error %v", err, permanent)
	}
	if got != "" {
		t.Errorf("result = %q, want the zero value", got)
	}
	if calls != 1 {
		t.Errorf("build was called %d times, want once", calls)
	}
}

func TestWithSeedAttemptsReportsExhaustion(t *testing.T) {
	calls := 0
	cause := &RetryableError{Err: errors.New("placement exhausted")}
	_, err := WithSeedAttempts(t.Context(), 2, 17, func(int64) (string, error) {
		calls++
		return "", cause
	})
	if calls != 2 {
		t.Errorf("build was called %d times, want 2", calls)
	}
	want := fmt.Sprintf("generation failed after 2 seed attempts (last seed %d): placement exhausted", AttemptSeed(17, 1))
	if err == nil || err.Error() != want {
		t.Errorf("error = %v, want %q", err, want)
	}
	if !errors.Is(err, cause) {
		t.Errorf("error %v does not wrap the last attempt's error", err)
	}
}

func TestWithSeedAttemptsRejectsNoAttempts(t *testing.T) {
	_, err := WithSeedAttempts(t.Context(), 0, 1, func(int64) (string, error) {
		t.Error("build was called")
		return "", nil
	})
	if err == nil {
		t.Error("expected an error for zero attempts")
	}
}

func TestWithSeedAttemptsStopsWhenTheContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := WithSeedAttempts(ctx, 3, 1, func(int64) (string, error) {
		t.Error("build was called")
		return "", nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestWithSeedAttemptsStopsBetweenAttempts(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	calls := 0
	_, err := WithSeedAttempts(ctx, 3, 1, func(int64) (string, error) {
		calls++
		cancel()
		return "", &RetryableError{Err: errors.New("placement exhausted")}
	})
	if calls != 1 {
		t.Errorf("build was called %d times, want once", calls)
	}
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}
