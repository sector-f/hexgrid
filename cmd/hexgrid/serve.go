package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"time"

	"github.com/sector-f/hexgrid/internal/weblimit"
	"github.com/spf13/cobra"
)

const maxRequestBody = 1 << 20 // 1 MiB

const landingPage = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>hexgrid</title>
</head>
<body>
  <h1>hexgrid</h1>
  <ul>
    <li><a href="/circuit">Circuit motif generator</a></li>
    <li><a href="/pcb">PCB layout generator</a></li>
    <li><a href="/district">District map generator</a></li>
    <li><a href="/truchet">Truchet tile generator</a></li>
    <li><a href="/drainage">Drainage network generator</a></li>
    <li><a href="/vault">Data vault generator</a></li>
    <li><a href="/sigil">Sigil generator</a></li>
  </ul>
</body>
</html>
`

var (
	paintPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$`)

	// generationSlots limits the number of generations that run at the same time.
	// All generators share these slots.
	generationSlots = weblimit.NewSlots(runtime.NumCPU())
	// generationTimeout is the time limit of one generation request, including
	// the wait for a slot. Tests shorten it.
	generationTimeout = weblimit.Timeout
)

type generateResponse struct {
	SVG string `json:"svg"`
}

type pageData struct {
	Seed    string
	Presets []colorPreset
}

// newServeCommand builds the serve subcommand.
func newServeCommand() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the web interfaces of the generators",
		Long:  "Serve the web interfaces of the circuit, pcb, district, truchet, drainage, vault, and sigil generators over HTTP.",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			server := &http.Server{
				Addr:              addr,
				Handler:           securityHeaders(newServeMux()),
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       15 * time.Second,
				WriteTimeout:      90 * time.Second,
				IdleTimeout:       60 * time.Second,
			}

			log.Printf("hexgrid web UI available at http://%s", addr)
			if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&addr, "addr", "127.0.0.1:8080", "HTTP listen address.")
	return cmd
}

// newServeMux builds the routes of the web interfaces.
func newServeMux() *http.ServeMux {
	mux := http.NewServeMux()
	// The {$} suffix limits this route to "/", so other unknown paths return 404.
	mux.HandleFunc("GET /{$}", handleLandingPage)
	mux.HandleFunc("GET /circuit", handleCircuitPage)
	mux.HandleFunc("GET /pcb", handlePCBPage)
	mux.HandleFunc("GET /district", handleDistrictPage)
	mux.HandleFunc("GET /truchet", handleTruchetPage)
	mux.HandleFunc("GET /drainage", handleDrainagePage)
	mux.HandleFunc("GET /vault", handleVaultPage)
	mux.HandleFunc("GET /sigil", handleSigilPage)
	mux.HandleFunc("POST /api/circuit/generate", handleCircuitGenerate)
	mux.HandleFunc("POST /api/pcb/generate", handlePCBGenerate)
	mux.HandleFunc("POST /api/district/generate", handleDistrictGenerate)
	mux.HandleFunc("POST /api/truchet/generate", handleTruchetGenerate)
	mux.HandleFunc("POST /api/drainage/generate", handleDrainageGenerate)
	mux.HandleFunc("POST /api/vault/generate", handleVaultGenerate)
	mux.HandleFunc("POST /api/sigil/generate", handleSigilGenerate)
	return mux
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; connect-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self' 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func handleLandingPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if _, err := io.WriteString(w, landingPage); err != nil {
		log.Printf("write landing page: %v", err)
	}
}

// servePage renders a generator page with a new random seed and the page's
// color presets.
func servePage(w http.ResponseWriter, page *template.Template, presets []colorPreset) {
	seed, err := randomSeed()
	if err != nil {
		http.Error(w, "could not initialize random seed", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, pageData{Seed: strconv.FormatInt(seed, 10), Presets: presets}); err != nil {
		log.Printf("render %s template: %v", page.Name(), err)
	}
}

// decodeJSON decodes the single JSON object in body into request. It rejects
// fields that request does not have.
func decodeJSON(body io.Reader, request any) error {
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

// serveGeneration waits for a generation slot, calls generate, and writes either
// the SVG or an error to w.
func serveGeneration(w http.ResponseWriter, r *http.Request, generate func(context.Context) (string, error)) {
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
