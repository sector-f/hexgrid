package circuit

import (
	"context"
	"errors"
	"math/rand"
	"testing"

	"github.com/sector-f/hexgrid/geometry"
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

func TestRouteStopsWhenTheContextIsCancelled(t *testing.T) {
	opts := DefaultOptions()
	rng := rand.New(rand.NewSource(42))
	components, edges, err := chooseComponents(t.Context(), opts, rng)
	if err != nil {
		t.Fatal(err)
	}
	rt := newRouter(opts, components, edges, geometry.OrientationBaseAngle(opts.Orientation), rng)
	if _, _, err := rt.route(cancelledContext(t)); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}

func TestChooseComponentsStopsWhenTheContextIsCancelled(t *testing.T) {
	_, _, err := chooseComponents(cancelledContext(t), DefaultOptions(), rand.New(rand.NewSource(42)))
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want one that wraps context.Canceled", err)
	}
}
