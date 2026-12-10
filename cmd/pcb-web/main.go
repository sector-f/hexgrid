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

	"github.com/sector-f/hexgrid/generators/pcb"
	"github.com/sector-f/hexgrid/internal/weblimit"
)

//go:embed index.html
var indexHTML string

const maxRequestBody = 1 << 20 // 1 MiB

var (
	indexTemplate = template.Must(template.New("index").Parse(indexHTML))
	paintPattern  = regexp.MustCompile("^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$")

	// generationSlots limits the number of generations that run at the same time.
	generationSlots = weblimit.NewSlots(runtime.NumCPU())
	// generationTimeout is the time limit of one generation request, including
	// the wait for a slot. Tests shorten it.
	generationTimeout = weblimit.Timeout
)

type generateRequest struct {
	Width                                 float64 `json:"width"`
	Height                                float64 `json:"height"`
	BaseColor                             string  `json:"baseColor"`
	GridColor                             string  `json:"gridColor"`
	AccentColor                           string  `json:"accentColor"`
	BaseGlow                              bool    `json:"baseGlow"`
	BaseGlowBlurRadius                    float64 `json:"baseGlowBlurRadius"`
	BaseGlowOpacity                       float64 `json:"baseGlowOpacity"`
	AccentGlow                            bool    `json:"accentGlow"`
	AccentGlowBlurRadius                  float64 `json:"accentGlowBlurRadius"`
	AccentGlowOpacity                     float64 `json:"accentGlowOpacity"`
	Background                            string  `json:"background"`
	ComponentCount                        int     `json:"componentCount"`
	ClusterCount                          int     `json:"clusterCount"`
	MinComponentsPerCluster               int     `json:"minComponentsPerCluster"`
	MinPowerSourcesPerCluster             int     `json:"minPowerSourcesPerCluster"`
	MaxPowerSourcesPerCluster             int     `json:"maxPowerSourcesPerCluster"`
	ComponentRadius                       float64 `json:"componentRadius"`
	PowerSourceComponentRadius            float64 `json:"powerSourceComponentRadius"`
	ComponentMinRadius                    float64 `json:"componentMinRadius"`
	ComponentMaxRadius                    float64 `json:"componentMaxRadius"`
	ComponentStrokeWidth                  float64 `json:"componentStrokeWidth"`
	ComponentMiddleHexagonScale           float64 `json:"componentMiddleHexagonScale"`
	ComponentInnerHexagonScale            float64 `json:"componentInnerHexagonScale"`
	Connections                           int     `json:"connections"`
	DecorativeTraceCount                  int     `json:"decorativeTraceCount"`
	DecorativeTraceMinLength              int     `json:"decorativeTraceMinLength"`
	DecorativeTraceMaxLength              int     `json:"decorativeTraceMaxLength"`
	DecorativeTraceMaxBends               int     `json:"decorativeTraceMaxBends"`
	InterClusterTraces                    bool    `json:"interClusterTraces"`
	MaxParallel                           int     `json:"maxParallel"`
	RouteAttempts                         int     `json:"routeAttempts"`
	GenerationAttempts                    int     `json:"generationAttempts"`
	Pitch                                 float64 `json:"pitch"`
	TraceStrokeWidth                      float64 `json:"traceStrokeWidth"`
	TraceSpacing                          float64 `json:"traceSpacing"`
	NodeRadius                            float64 `json:"nodeRadius"`
	ShowBackgroundGrid                    bool    `json:"showBackgroundGrid"`
	OmitPartialGridHexagons               bool    `json:"omitPartialGridHexagons"`
	GridRadius                            float64 `json:"gridRadius"`
	GridStrokeWidth                       float64 `json:"gridStrokeWidth"`
	TopPowerSourceCount                   int     `json:"topPowerSourceCount"`
	BottomPowerSourceCount                int     `json:"bottomPowerSourceCount"`
	PowerSourceSpacing                    string  `json:"powerSourceSpacing"`
	PowerSourceStyle                      string  `json:"powerSourceStyle"`
	ConstrainComponentsToPowerSourceSpan  bool    `json:"constrainComponentsToPowerSourceSpan"`
	ConstrainLayoutToPowerSourceTrapezoid bool    `json:"constrainLayoutToPowerSourceTrapezoid"`
	ConnectorInset                        float64 `json:"connectorInset"`
	Seed                                  string  `json:"seed"`
	SeedSet                               bool    `json:"seedSet"`
}

type generateResponse struct {
	SVG string `json:"svg"`
}

type pageData struct {
	Seed string
}

// defaultRequest returns the request that describes pcb.DefaultOptions.
func defaultRequest() generateRequest {
	o := pcb.DefaultOptions()
	return generateRequest{
		Width:                                 o.Width,
		Height:                                o.Height,
		BaseColor:                             o.BaseColor,
		GridColor:                             o.GridColor,
		AccentColor:                           o.AccentColor,
		BaseGlow:                              o.BaseGlow,
		BaseGlowBlurRadius:                    o.BaseGlowBlurRadius,
		BaseGlowOpacity:                       o.BaseGlowOpacity,
		AccentGlow:                            o.AccentGlow,
		AccentGlowBlurRadius:                  o.AccentGlowBlurRadius,
		AccentGlowOpacity:                     o.AccentGlowOpacity,
		Background:                            o.Background,
		ComponentCount:                        o.ComponentCount,
		ClusterCount:                          o.ClusterCount,
		MinComponentsPerCluster:               o.MinComponentsPerCluster,
		MinPowerSourcesPerCluster:             o.MinPowerSourcesPerCluster,
		MaxPowerSourcesPerCluster:             o.MaxPowerSourcesPerCluster,
		ComponentRadius:                       o.ComponentRadius,
		PowerSourceComponentRadius:            o.PowerSourceComponentRadius,
		ComponentMinRadius:                    o.ComponentMinRadius,
		ComponentMaxRadius:                    o.ComponentMaxRadius,
		ComponentStrokeWidth:                  o.ComponentStrokeWidth,
		ComponentMiddleHexagonScale:           o.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:            o.ComponentInnerHexagonScale,
		Connections:                           o.Connections,
		DecorativeTraceCount:                  o.DecorativeTraceCount,
		DecorativeTraceMinLength:              o.DecorativeTraceMinLength,
		DecorativeTraceMaxLength:              o.DecorativeTraceMaxLength,
		DecorativeTraceMaxBends:               o.DecorativeTraceMaxBends,
		InterClusterTraces:                    o.InterClusterTraces,
		MaxParallel:                           o.MaxParallel,
		RouteAttempts:                         o.RouteAttempts,
		GenerationAttempts:                    o.GenerationAttempts,
		Pitch:                                 o.Pitch,
		TraceStrokeWidth:                      o.TraceStrokeWidth,
		TraceSpacing:                          o.TraceSpacing,
		NodeRadius:                            o.NodeRadius,
		ShowBackgroundGrid:                    o.ShowBackgroundGrid,
		OmitPartialGridHexagons:               o.OmitPartialGridHexagons,
		GridRadius:                            o.GridRadius,
		GridStrokeWidth:                       o.GridStrokeWidth,
		TopPowerSourceCount:                   o.TopPowerSourceCount,
		BottomPowerSourceCount:                o.BottomPowerSourceCount,
		PowerSourceSpacing:                    string(o.PowerSourceSpacing),
		PowerSourceStyle:                      string(o.PowerSourceStyle),
		ConstrainComponentsToPowerSourceSpan:  o.ConstrainComponentsToPowerSourceSpan,
		ConstrainLayoutToPowerSourceTrapezoid: o.ConstrainLayoutToPowerSourceTrapezoid,
		ConnectorInset:                        o.ConnectorInset,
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

	log.Printf("PCB layout web UI available at http://%s", *addr)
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
func generate(ctx context.Context, options pcb.Options) (string, error) {
	defer generationSlots.Release()
	svgText, _, _, err := pcb.GenerateContext(ctx, options)
	return svgText, err
}

// options converts the request into generator options. It enforces the server's
// resource limits and the checks that apply only to web requests, and it leaves
// the other checks to pcb.Options.Validate.
func (r generateRequest) options() (pcb.Options, error) {
	if r.Width > 100 || r.Height > 100 {
		return pcb.Options{}, fmt.Errorf("canvas width and height cannot exceed 100 inches")
	}
	// This check comes before Validate, because the cost of validation and of
	// generation grows with the number of cells.
	if err := weblimit.CheckLatticeCells(r.Width, r.Height, r.Pitch); err != nil {
		return pcb.Options{}, err
	}
	gridColor := strings.TrimSpace(r.GridColor)
	if !paintPattern.MatchString(r.BaseColor) || !paintPattern.MatchString(r.AccentColor) {
		return pcb.Options{}, fmt.Errorf("base and accent colors must be hex colors or CSS color names")
	}
	if gridColor != "" && !paintPattern.MatchString(gridColor) {
		return pcb.Options{}, fmt.Errorf("grid color must be a hex color or a CSS color name")
	}
	if r.Background != "none" && r.Background != "transparent" && !paintPattern.MatchString(r.Background) {
		return pcb.Options{}, fmt.Errorf("background must be none, transparent, a hex color, or a CSS color name")
	}
	if r.ComponentCount > 500 {
		return pcb.Options{}, fmt.Errorf("component count cannot exceed 500")
	}
	if r.ClusterCount > 50 {
		return pcb.Options{}, fmt.Errorf("cluster count cannot exceed 50")
	}
	if r.Connections > 1000 {
		return pcb.Options{}, fmt.Errorf("extra connection count cannot exceed 1000")
	}
	if r.RouteAttempts > 1000 {
		return pcb.Options{}, fmt.Errorf("route attempts cannot exceed 1000")
	}
	if r.TopPowerSourceCount > 100 || r.BottomPowerSourceCount > 100 {
		return pcb.Options{}, fmt.Errorf("top and bottom contact counts cannot exceed 100")
	}

	var seed *int64
	if r.SeedSet {
		if strings.TrimSpace(r.Seed) == "" {
			return pcb.Options{}, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
		}
		parsedSeed, err := strconv.ParseInt(strings.TrimSpace(r.Seed), 10, 64)
		if err != nil {
			return pcb.Options{}, fmt.Errorf("seed must be a signed 64-bit integer")
		}
		seed = &parsedSeed
	}

	options := pcb.Options{
		Width:                                 r.Width,
		Height:                                r.Height,
		BaseColor:                             r.BaseColor,
		GridColor:                             gridColor,
		AccentColor:                           r.AccentColor,
		BaseGlow:                              r.BaseGlow,
		BaseGlowBlurRadius:                    r.BaseGlowBlurRadius,
		BaseGlowOpacity:                       r.BaseGlowOpacity,
		AccentGlow:                            r.AccentGlow,
		AccentGlowBlurRadius:                  r.AccentGlowBlurRadius,
		AccentGlowOpacity:                     r.AccentGlowOpacity,
		Background:                            r.Background,
		ComponentCount:                        r.ComponentCount,
		ClusterCount:                          r.ClusterCount,
		MinComponentsPerCluster:               r.MinComponentsPerCluster,
		MinPowerSourcesPerCluster:             r.MinPowerSourcesPerCluster,
		MaxPowerSourcesPerCluster:             r.MaxPowerSourcesPerCluster,
		Connections:                           r.Connections,
		DecorativeTraceCount:                  r.DecorativeTraceCount,
		DecorativeTraceMinLength:              r.DecorativeTraceMinLength,
		DecorativeTraceMaxLength:              r.DecorativeTraceMaxLength,
		DecorativeTraceMaxBends:               r.DecorativeTraceMaxBends,
		InterClusterTraces:                    r.InterClusterTraces,
		MaxParallel:                           r.MaxParallel,
		RouteAttempts:                         r.RouteAttempts,
		GenerationAttempts:                    r.GenerationAttempts,
		Pitch:                                 r.Pitch,
		ComponentRadius:                       r.ComponentRadius,
		PowerSourceComponentRadius:            r.PowerSourceComponentRadius,
		ComponentMinRadius:                    r.ComponentMinRadius,
		ComponentMaxRadius:                    r.ComponentMaxRadius,
		ComponentStrokeWidth:                  r.ComponentStrokeWidth,
		ComponentMiddleHexagonScale:           r.ComponentMiddleHexagonScale,
		ComponentInnerHexagonScale:            r.ComponentInnerHexagonScale,
		TraceStrokeWidth:                      r.TraceStrokeWidth,
		TraceSpacing:                          r.TraceSpacing,
		NodeRadius:                            r.NodeRadius,
		ShowBackgroundGrid:                    r.ShowBackgroundGrid,
		OmitPartialGridHexagons:               r.OmitPartialGridHexagons,
		GridRadius:                            r.GridRadius,
		GridStrokeWidth:                       r.GridStrokeWidth,
		TopPowerSourceCount:                   r.TopPowerSourceCount,
		BottomPowerSourceCount:                r.BottomPowerSourceCount,
		PowerSourceSpacing:                    pcb.PowerSourceSpacing(r.PowerSourceSpacing),
		PowerSourceStyle:                      pcb.PowerSourceStyle(r.PowerSourceStyle),
		ConstrainComponentsToPowerSourceSpan:  r.ConstrainComponentsToPowerSourceSpan,
		ConstrainLayoutToPowerSourceTrapezoid: r.ConstrainLayoutToPowerSourceTrapezoid,
		ConnectorInset:                        r.ConnectorInset,
		Seed:                                  seed,
	}
	if err := options.Validate(); err != nil {
		return pcb.Options{}, err
	}
	return options, nil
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
