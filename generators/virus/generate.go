package virus

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sector-f/hexgrid"
	"github.com/sector-f/hexgrid/internal/genutil"
)

// errCanvasTooSmall reports that the canvas has no room for the core and a
// subnet.
var errCanvasTooSmall = errors.New("the canvas has no room for the core and a subnet; increase the canvas size or reduce the pitch")

// errIsolatedSubnet reports that the backbone could not reach every subnet,
// so that the virus could not spread to or from the subnets that it misses.
var errIsolatedSubnet = errors.New("the backbone cannot reach every subnet; reduce the pitch or the device counts, enlarge the canvas, or request fewer subnets")

// networkAttempts is the number of seeds that buildConnectedNetwork tries.
const networkAttempts = 10

// Generate constructs and renders a virus image, and it returns the SVG.
func Generate(options Options) (string, error) {
	return GenerateContext(context.Background(), options)
}

// GenerateContext is like Generate, but it stops if ctx is done, in which case it
// returns an error that wraps ctx.Err().
func GenerateContext(ctx context.Context, options Options) (string, error) {
	scene, err := GenerateScene(ctx, options)
	if err != nil {
		return "", err
	}
	svg, err := hexgrid.Render(scene)
	if err != nil {
		return "", fmt.Errorf("render virus image: %w", err)
	}
	return svg, nil
}

// GenerateScene builds the scene that GenerateContext renders, without
// rendering it. The scene's Metadata holds the options and the seed, as the
// metadata of the SVG does. Like GenerateContext, GenerateScene stops if ctx is
// done, in which case it returns an error that wraps ctx.Err().
func GenerateScene(ctx context.Context, options Options) (hexgrid.Scene, error) {
	o, err := normalizeOptions(options)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	seed := time.Now().UnixNano()
	if o.Seed != nil {
		seed = *o.Seed
	}
	o.Seed = &seed
	metadata, err := genutil.EncodeMetadata(generatorName, AlgorithmVersion, seed, o)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	canvas := o.Canvas
	o.Canvas = canvas.Design()

	n, err := buildConnectedNetwork(ctx, o, seed)
	if err != nil {
		return hexgrid.Scene{}, err
	}
	// The outbreak draws its random numbers from a source of its own, so that
	// Steps and Virulence change the outbreak but never the network.
	ob := simulate(n, o, rand.New(rand.NewSource(seed+1)))
	scene := canvas.Finish(ctx, draw(n, o, ob).scene(metadata))
	return o.FrameOptions.Apply(ctx, scene, frameDesign(n, o, ob)), nil
}

// buildConnectedNetwork builds the network with the given seed. If the
// backbone cannot reach every subnet, which can happen if the subnets are
// crowded, it tries again with seeds that genutil.AttemptSeed derives from
// seed. It makes at most networkAttempts attempts. The derived seeds are
// reproducible, so the same seed always builds the same network.
func buildConnectedNetwork(ctx context.Context, o Options, seed int64) (*network, error) {
	return genutil.WithSeedAttempts(ctx, networkAttempts, seed, func(attemptSeed int64) (*network, error) {
		return buildNetwork(ctx, o, rand.New(rand.NewSource(attemptSeed)))
	})
}
