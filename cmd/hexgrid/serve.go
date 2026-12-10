package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/sector-f/hexgrid/internal/weblimit"
	"github.com/spf13/pflag"
)

const maxRequestBody = 1 << 20 // 1 MiB

var (
	//go:embed index.html
	indexHTML string
	//go:embed circuit.html
	circuitHTML string
	//go:embed pcb.html
	pcbHTML string

	circuitTemplate = template.Must(template.New("circuit").Parse(circuitHTML))
	pcbTemplate     = template.Must(template.New("pcb").Parse(pcbHTML))

	paintPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$`)

	// generationSlots limits the number of generations that run at the same
	// time. Both generators share these slots.
	generationSlots = weblimit.NewSlots(runtime.NumCPU())
	// generationTimeout is the time limit of one generation request, including
	// the wait for a slot. Tests shorten it.
	generationTimeout = weblimit.Timeout
)

type generateResponse struct {
	SVG string `json:"svg"`
}

type pageData struct {
	Seed string
}

// runServe serves the web interfaces until the server fails.
func runServe(arguments []string, stderr io.Writer) error {
	flags := pflag.NewFlagSet("hexgrid serve", pflag.ContinueOnError)
	flags.SetOutput(stderr)
	addr := flags.String("addr", "127.0.0.1:8080", "HTTP listen address.")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [flags]\n\nServe the web interfaces of the circuit and pcb generators.\n\nFlags:\n", flags.Name())
		flags.PrintDefaults()
	}
	if err := flags.Parse(arguments); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %s", strings.Join(flags.Args(), " "))
	}

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}
	server := &http.Server{
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      90 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("hexgrid web UI available at http://%s", listener.Addr())
	if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("error: %w", err)
	}
	return nil
}

// newHandler returns the handler of every page and API route.
func newHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", handleLanding)
	mux.HandleFunc("GET /circuit", handlePage(circuitTemplate))
	mux.HandleFunc("GET /pcb", handlePage(pcbTemplate))
	mux.HandleFunc("POST /api/circuit/generate", handleCircuitGenerate)
	mux.HandleFunc("POST /api/pcb/generate", handlePCBGenerate)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; connect-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// handleLanding serves the page that links to the generator pages.
func handleLanding(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := io.WriteString(w, indexHTML); err != nil {
		log.Printf("write landing page: %v", err)
	}
}

// handlePage serves a generator page, and puts a new random seed in its form.
func handlePage(page *template.Template) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		seed, err := randomSeed()
		if err != nil {
			http.Error(w, "could not initialize random seed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Execute(w, pageData{Seed: strconv.FormatInt(seed, 10)}); err != nil {
			log.Printf("render %s page: %v", page.Name(), err)
		}
	}
}

// decodeRequest decodes the single JSON object in body into request. The fields
// that the object omits keep the values that request already holds.
func decodeRequest(body io.Reader, request any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(request); err != nil {
		return err
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("expected a single JSON object")
	}
	return nil
}

// readRequest decodes the body of r into request. If the body is invalid,
// readRequest writes an error response and returns false.
func readRequest(w http.ResponseWriter, r *http.Request, request any) bool {
	if err := decodeRequest(http.MaxBytesReader(w, r.Body, maxRequestBody), request); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return false
	}
	return true
}

// respondWithSVG calls generate when a generation slot is free, and writes the
// response for its result. The context that generate receives ends when the
// request ends or when generationTimeout passes.
func respondWithSVG(w http.ResponseWriter, r *http.Request, generate func(context.Context) (string, error)) {
	ctx, cancel := context.WithTimeout(r.Context(), generationTimeout)
	defer cancel()
	if !generationSlots.Acquire(ctx) {
		writeJSONError(w, http.StatusServiceUnavailable, "the server is busy; try again later")
		return
	}
	svgText, err := generateInSlot(ctx, generate)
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

// generateInSlot runs one generation and then releases the slot that the caller
// acquired. The deferred call also releases the slot if the generator panics.
func generateInSlot(ctx context.Context, generate func(context.Context) (string, error)) (string, error) {
	defer generationSlots.Release()
	return generate(ctx)
}

// parseSeed returns nil if set is false, so that the generator chooses a seed.
func parseSeed(text string, set bool) (*int64, error) {
	if !set {
		return nil, nil
	}
	if strings.TrimSpace(text) == "" {
		return nil, fmt.Errorf("enter an integer seed or turn off the fixed-seed option")
	}
	seed, err := strconv.ParseInt(strings.TrimSpace(text), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("seed must be a signed 64-bit integer")
	}
	return &seed, nil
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
