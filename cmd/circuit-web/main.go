package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sector-f/hexgrid/generators/circuit"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed index.html
var indexHTML string

const maxRequestBody = 1 << 20 // 1 MiB

var (
	indexTemplate = template.Must(template.New("index").Parse(indexHTML))
	paintPattern  = regexp.MustCompile(`^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$`)

	// generationSlots limits the number of generations that run at the same time.
	generationSlots = weblimit.NewSlots(runtime.NumCPU())
	// generationTimeout is the time limit of one generation request, including
	// the wait for a slot. Tests shorten it.
	generationTimeout = weblimit.Timeout
)

type generateRequest struct {
	Width                   float64 `json:"width"`
	Height                  float64 `json:"height"`
	Color                   string  `json:"color"`
	GridColor               string  `json:"gridColor"`
	Background              string  `json:"background"`
	Orientation             string  `json:"orientation"`
	ComponentCount          int     `json:"componentCount"`
	ComponentRadius         float64 `json:"componentRadius"`
	RoutingPitch            float64 `json:"routingPitch"`
	AutoRoutingPitch        bool    `json:"autoRoutingPitch"`
	GridRadius              float64 `json:"gridRadius"`
	GridGap                 float64 `json:"gridGap"`
	GridWidth               float64 `json:"gridWidth"`
	OmitPartialGridHexagons bool    `json:"omitPartialGridHexagons"`
	Connections             int     `json:"connections"`
	MaxParallel             int     `json:"maxParallel"`
	TrackCountWeights       string  `json:"trackCountWeights"`
	ParallelSpacing         float64 `json:"parallelSpacing"`
	StrokeWidth             float64 `json:"strokeWidth"`
	TraceWidth              float64 `json:"traceWidth"`
	NodeRadius              float64 `json:"nodeRadius"`
	TraceClearance          float64 `json:"traceClearance"`
	DetailProb              float64 `json:"detailProb"`
	ShowLabels              bool    `json:"showLabels"`
	LabelFont               string  `json:"labelFont"`
	LabelFontSize           float64 `json:"labelFontSize"`
	LabelProbability        float64 `json:"labelProbability"`
	FontColor               string  `json:"fontColor"`
	FontColorSpecified      bool    `json:"fontColorSpecified"`
	LabelDistance           float64 `json:"labelDistance"`
	LabelInsideComponents   bool    `json:"labelInsideComponents"`
	MaxRouteSteps           int     `json:"maxRouteSteps"`
	RouteAttempts           int     `json:"routeAttempts"`
	GenerationAttempts      int     `json:"generationAttempts"`
	Seed                    string  `json:"seed"`
	SeedSet                 bool    `json:"seedSet"`
}

type generateResponse struct {
	SVG string `json:"svg"`
}

type pageData struct {
	Seed string
}

// defaultRequest returns the request that describes circuit.DefaultOptions.
func defaultRequest() generateRequest {
	o := circuit.DefaultOptions()
	weights := make([]string, len(o.TrackCountWeights))
	for i, weight := range o.TrackCountWeights {
		weights[i] = strconv.FormatFloat(weight, 'g', -1, 64)
	}
	return generateRequest{
		Width:                   o.Width,
		Height:                  o.Height,
		Color:                   o.Color,
		GridColor:               o.GridColor,
		Background:              o.Background,
		Orientation:             o.Orientation,
		ComponentCount:          o.ComponentCount,
		ComponentRadius:         o.ComponentRadius,
		RoutingPitch:            o.RoutingPitch,
		AutoRoutingPitch:        o.AutoRoutingPitch,
		GridRadius:              o.GridRadius,
		GridGap:                 o.GridGap,
		GridWidth:               o.GridWidth,
		OmitPartialGridHexagons: o.OmitPartialGridHexagons,
		Connections:             o.Connections,
		MaxParallel:             o.MaxParallel,
		TrackCountWeights:       strings.Join(weights, ","),
		ParallelSpacing:         o.ParallelSpacing,
		StrokeWidth:             o.StrokeWidth,
		TraceWidth:              o.TraceWidth,
		NodeRadius:              o.NodeRadius,
		TraceClearance:          o.TraceClearance,
		DetailProb:              o.DetailProb,
		ShowLabels:              o.ShowLabels,
		LabelFont:               o.LabelFont,
		LabelFontSize:           o.LabelFontSize,
		LabelProbability:        o.LabelProbability,
		FontColor:               o.FontColor,
		LabelDistance:           o.LabelDistance,
		LabelInsideComponents:   o.LabelInsideComponents,
		MaxRouteSteps:           o.MaxRouteSteps,
		RouteAttempts:           o.RouteAttempts,
		GenerationAttempts:      o.GenerationAttempts,
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", handleIndex)
	mux.HandleFunc("POST /api/generate", handleGenerate)

	server := &http.Server{
		Addr:              *addr,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("Circuit motif web UI available at http://%s", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; connect-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	seed, err := randomSeed()
	if err != nil {
		http.Error(w, "could not initialize random seed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := indexTemplate.Execute(w, pageData{Seed: strconv.FormatInt(seed, 10)}); err != nil {
		log.Printf("render index template: %v", err)
	}
}

// decodeRequest reads one JSON request object from body. The fields that the
// object omits keep the values that defaultRequest gives them.
func decodeRequest(body io.Reader) (generateRequest, error) {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	request := defaultRequest()
	if err := decoder.Decode(&request); err != nil {
		return generateRequest{}, err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return generateRequest{}, errors.New("expected a single JSON object")
	}
	return request, nil
}

func handleGenerate(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	request, err := decodeRequest(r.Body)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	options, err := request.options()
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), generationTimeout)
	defer cancel()
	if !generationSlots.Acquire(ctx) {
		writeJSONError(w, http.StatusServiceUnavailable, "the server is busy; try again later")
		return
	}
	svgText, err := generate(ctx, options)
	if errors.Is(err, context.DeadlineExceeded) {
		writeJSONError(w, http.StatusGatewayTimeout, "generation took longer than the server allows; reduce the size of the layout")
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(generateResponse{SVG: svgText}); err != nil {
		log.Printf("write generation response: %v", err)
	}
}

// generate runs one generation and then releases the slot that the caller
// acquired. The deferred call also releases the slot if the generator panics.
func generate(ctx context.Context, options circuit.Options) (string, error) {
	defer generationSlots.Release()
	svgText, _, _, err := circuit.GenerateContext(ctx, options)
	return svgText, err
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to circuit.Options.Validate.
func (r generateRequest) options() (circuit.Options, error) {
	if r.Width > 100 || r.Height > 100 {
		return circuit.Options{}, fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	if !paintPattern.MatchString(r.Color) {
		return circuit.Options{}, fmt.Errorf("color must be a hex color or a CSS color name")
	}
	// This check comes before Validate, because the cost of validation and of
	// generation grows with the number of cells.
	if err := weblimit.CheckLatticeCells(r.Width, r.Height, r.RoutingPitch); err != nil {
		return circuit.Options{}, err
	}
	gridColor := strings.TrimSpace(r.GridColor)
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return circuit.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return circuit.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}
	if r.FontColorSpecified && !paintPattern.MatchString(r.FontColor) {
		return circuit.Options{}, fmt.Errorf("font color must be a hex color or a CSS color name")
	}
	if r.ComponentCount > 500 {
		return circuit.Options{}, fmt.Errorf("component count cannot exceed 500")
	}
	if r.Connections > 1000 {
		return circuit.Options{}, fmt.Errorf("connections cannot exceed 1000")
	}
	if r.MaxParallel > 12 {
		return circuit.Options{}, fmt.Errorf("max parallel cannot exceed 12")
	}
	if r.MaxRouteSteps > 1000 {
		return circuit.Options{}, fmt.Errorf("max route steps cannot exceed 1000")
	}
	if r.RouteAttempts > 1000 {
		return circuit.Options{}, fmt.Errorf("route attempts cannot exceed 1000")
	}
	weights, err := parseWeights(r.TrackCountWeights)
	if err != nil {
		return circuit.Options{}, err
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return circuit.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return circuit.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	// The color input on the page always holds a value, so the checkbox decides
	// whether the generator receives that value.
	var fontColor string
	if r.FontColorSpecified {
		fontColor = r.FontColor
	}

	options := circuit.Options{
		Width:                   r.Width,
		Height:                  r.Height,
		Color:                   r.Color,
		GridColor:               gridColor,
		Background:              r.Background,
		Orientation:             r.Orientation,
		ComponentCount:          r.ComponentCount,
		ComponentRadius:         r.ComponentRadius,
		RoutingPitch:            r.RoutingPitch,
		AutoRoutingPitch:        r.AutoRoutingPitch,
		GridRadius:              r.GridRadius,
		GridGap:                 r.GridGap,
		GridWidth:               r.GridWidth,
		OmitPartialGridHexagons: r.OmitPartialGridHexagons,
		Connections:             r.Connections,
		MaxParallel:             r.MaxParallel,
		TrackCountWeights:       weights,
		ParallelSpacing:         r.ParallelSpacing,
		StrokeWidth:             r.StrokeWidth,
		TraceWidth:              r.TraceWidth,
		NodeRadius:              r.NodeRadius,
		TraceClearance:          r.TraceClearance,
		DetailProb:              r.DetailProb,
		ShowLabels:              r.ShowLabels,
		LabelFont:               r.LabelFont,
		LabelFontSize:           r.LabelFontSize,
		LabelProbability:        r.LabelProbability,
		FontColor:               fontColor,
		LabelDistance:           r.LabelDistance,
		LabelInsideComponents:   r.LabelInsideComponents,
		MaxRouteSteps:           r.MaxRouteSteps,
		RouteAttempts:           r.RouteAttempts,
		GenerationAttempts:      r.GenerationAttempts,
		Seed:                    seed,
	}
	if err := options.Validate(); err != nil {
		return circuit.Options{}, err
	}
	return options, nil
}

// parseWeights parses a comma-separated list of numbers.
func parseWeights(value string) ([]float64, error) {
	parts := strings.Split(value, ",")
	weights := make([]float64, len(parts))
	for i, part := range parts {
		weight, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return nil, fmt.Errorf("track-count weights must be comma-separated numbers")
		}
		weights[i] = weight
	}
	return weights, nil
}

func randomSeed() (int64, error) {
	var data [8]byte
	if _, err := rand.Read(data[:]); err != nil {
		return 0, err
	}
	return int64(binary.LittleEndian.Uint64(data[:])), nil
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
