package circuit

import (
	"errors"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

func TestDefaultGenerationAttempts(t *testing.T) {
	if got := DefaultOptions().GenerationAttempts; got != 4 {
		t.Fatalf("default generation attempts = %d, want 4", got)
	}
}

func TestNormalizeOptionsRejectsInvalidGenerationAttempts(t *testing.T) {
	for _, attempts := range []int{0, -1, maxGenerationAttempts + 1} {
		opts := DefaultOptions()
		opts.GenerationAttempts = attempts
		if _, err := normalizeOptions(opts); err == nil {
			t.Errorf("generation attempts %d should be rejected", attempts)
		}
	}
}

func TestGrowClustersMarksRandomPlacementFailureRetryable(t *testing.T) {
	_, err := growClusters(
		t.Context(),
		[]hexgrid.GridPosition{{Q: 0, R: 0}},
		[]hexgrid.GridPosition{{Q: 0, R: 0}},
		2,
		rand.New(rand.NewSource(1)),
	)
	if err == nil {
		t.Fatal("expected cluster growth to fail when there are no eligible cells")
	}
	var retryable *genutil.RetryableError
	if !errors.As(err, &retryable) {
		t.Fatalf("placement error %T is not marked retryable: %v", err, err)
	}
}
