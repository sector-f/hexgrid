package pcb

import (
	"context"
	"errors"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid"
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

func TestAddExtraSignalConnectionsStopsWhenTheContextIsCancelled(t *testing.T) {
	o := DefaultOptions()
	o.Connections = 1
	// The two components have no tree edge between them, so they are a candidate
	// for an extra connection.
	clusters := []clusterPlan{{Components: []placedComponent{
		{Position: hexgrid.GridPosition{Q: 0, R: 0}},
		{Position: hexgrid.GridPosition{Q: 2, R: 0}},
	}}}
	_, err := addExtraSignalConnections(cancelledContext(t), o, rand.New(rand.NewSource(1)), clusters, nil, nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestAddInterClusterConnectionsStopsWhenTheContextIsCancelled(t *testing.T) {
	o := DefaultOptions()
	o.InterClusterTraces = true
	clusters := []clusterPlan{
		{ID: 0, Components: []placedComponent{{Position: hexgrid.GridPosition{Q: 0, R: 0}}}},
		{ID: 1, Components: []placedComponent{{Position: hexgrid.GridPosition{Q: 5, R: 0}}}},
	}
	// The function chooses how many cluster pairs to connect, and with this seed
	// it chooses one.
	_, err := addInterClusterConnections(cancelledContext(t), o, rand.New(rand.NewSource(1)), clusters, nil, nil, nil)
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}
