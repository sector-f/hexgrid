package pcb

import (
	"context"
	"errors"
	"math/rand"
	"testing"
)

func cancelledContext(t *testing.T) context.Context {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func TestGenerateContextReturnsTheContextError(t *testing.T) {
	_, _, _, err := GenerateContext(cancelledContext(t), DefaultOptions())
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestPlaceClustersStopsWhenTheContextIsCancelled(t *testing.T) {
	o, err := normalizeOptions(DefaultOptions())
	if err != nil {
		t.Fatal(err)
	}
	top, bottom, err := powerSourcePositions(o)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = placeClusters(cancelledContext(t), o, rand.New(rand.NewSource(1)), top, bottom)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestRoutePowerFeedsStopsWhenTheContextIsCancelled(t *testing.T) {
	// With no feeds to route, the first pass would succeed.
	if routePowerFeeds(cancelledContext(t), 1, rand.New(rand.NewSource(1)), nil, nil, nil, nil) {
		t.Error("routePowerFeeds succeeded with a cancelled context")
	}
}

func TestAddDecorativeTracesStopsWhenTheContextIsCancelled(t *testing.T) {
	o := DefaultOptions()
	o.DecorativeTraceCount = 1
	clusters := []clusterPlan{{Components: []placedComponent{{}}}}
	_, err := addDecorativeTraces(cancelledContext(t), o, rand.New(rand.NewSource(1)), clusters, nil, nil, nil, nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}
