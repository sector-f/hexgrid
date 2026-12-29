// Package servecmd implements the serve subcommand of hexgrid, which serves
// the web interfaces of the generators and the editor over HTTP. The pages'
// HTML templates and the landing page's card images are in the web
// directory, and the program embeds them when you build it.
package servecmd

import (
	"context"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"regexp"
	"runtime"
	"strconv"
	"time"

	"github.com/sector-f/hexgrid/internal/weblimit"
	"github.com/spf13/cobra"
)

const maxRequestBody = 1 << 20 // 1 MiB

var (
	paintPattern = regexp.MustCompile(`^(#[0-9a-fA-F]{3}([0-9a-fA-F]{3})?|[A-Za-z]{1,32})$`)

	// generationSlots limits the number of generations that run at the same time.
	// All generators share these slots.
	generationSlots = weblimit.NewSlots(runtime.NumCPU())
)

type generateResponse struct {
	SVG string `json:"svg"`
	viewResponse
	// Notices describes the options that the generator adjusted.
	Notices []string `json:"notices,omitempty"`
	// Frame describes the automatic texts of the frame, if there is one.
	Frame []frameField `json:"frame,omitempty"`
}

// pageData is the data of a generator page's template.
type pageData struct {
	Seed    string
	Presets []colorPreset
	// Page is the name of the current page, and Categories groups the
	// generator pages by category. The navigation bar uses both.
	Page       string
	Categories []generatorCategory
	// Editor describes the editor, which the navigation bar links to apart
	// from the generators.
	Editor generatorPage
	// Views reports whether the page can show the light view and the screen view.
	Views bool
	// Looks lists the looks of the screen view.
	Looks []screenLook
	// Defaults is the default request of the page's API. A generator page
	// fills its inputs from it, and the editor starts with it if the browser
	// has no saved layout.
	Defaults any
}

// NewCommand builds the serve subcommand.
func NewCommand() *cobra.Command {
	var addr string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the web interfaces of the generators",
		Long:  "Serve the web interfaces of the circuit, pcb, motherboard, breakout, district, city, kowloon, console, stack, hardware, truchet, drainage, dendrite, vault, sigil, core, serpent, hive, contour, landscape, fault, rupture, containment, void, collision, pulse, and virus generators over HTTP, together with the editor, where you draw your own components and traces.",
		Args:  cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			// The server has no WriteTimeout, because that would also limit how long a
			// generation can take.
			server := &http.Server{
				Addr:              addr,
				Handler:           securityHeaders(newServeMux()),
				ReadHeaderTimeout: 5 * time.Second,
				ReadTimeout:       15 * time.Second,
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
	mux.HandleFunc("GET /images/{name}", handleCardImage)
	mux.HandleFunc("GET /static/{name}", handleStatic)
	mux.HandleFunc("GET /circuit", handleCircuitPage)
	mux.HandleFunc("GET /pcb", handlePCBPage)
	mux.HandleFunc("GET /motherboard", handleMotherboardPage)
	mux.HandleFunc("GET /district", handleDistrictPage)
	mux.HandleFunc("GET /city", handleCityPage)
	mux.HandleFunc("GET /kowloon", handleKowloonPage)
	mux.HandleFunc("GET /console", handleConsolePage)
	mux.HandleFunc("GET /stack", handleStackPage)
	mux.HandleFunc("GET /breakout", handleBreakoutPage)
	mux.HandleFunc("GET /core", handleCorePage)
	mux.HandleFunc("GET /serpent", handleSerpentPage)
	mux.HandleFunc("GET /truchet", handleTruchetPage)
	mux.HandleFunc("GET /drainage", handleDrainagePage)
	mux.HandleFunc("GET /dendrite", handleDendritePage)
	mux.HandleFunc("GET /vault", handleVaultPage)
	mux.HandleFunc("GET /sigil", handleSigilPage)
	mux.HandleFunc("GET /hive", handleHivePage)
	mux.HandleFunc("GET /contour", handleContourPage)
	mux.HandleFunc("GET /landscape", handleLandscapePage)
	mux.HandleFunc("GET /fault", handleFaultPage)
	mux.HandleFunc("GET /rupture", handleRupturePage)
	mux.HandleFunc("GET /containment", handleContainmentPage)
	mux.HandleFunc("GET /hardware", handleHardwarePage)
	mux.HandleFunc("GET /void", handleVoidPage)
	mux.HandleFunc("GET /collision", handleCollisionPage)
	mux.HandleFunc("GET /pulse", handlePulsePage)
	mux.HandleFunc("GET /virus", handleVirusPage)
	mux.HandleFunc("GET /editor", handleEditorPage)
	mux.HandleFunc("POST /api/circuit/generate", handleCircuitGenerate)
	mux.HandleFunc("POST /api/pcb/generate", handlePCBGenerate)
	mux.HandleFunc("POST /api/motherboard/generate", handleMotherboardGenerate)
	mux.HandleFunc("POST /api/district/generate", handleDistrictGenerate)
	mux.HandleFunc("POST /api/city/generate", handleCityGenerate)
	mux.HandleFunc("POST /api/kowloon/generate", handleKowloonGenerate)
	mux.HandleFunc("POST /api/console/generate", handleConsoleGenerate)
	mux.HandleFunc("POST /api/stack/generate", handleStackGenerate)
	mux.HandleFunc("POST /api/breakout/generate", handleBreakoutGenerate)
	mux.HandleFunc("POST /api/core/generate", handleCoreGenerate)
	mux.HandleFunc("POST /api/serpent/generate", handleSerpentGenerate)
	mux.HandleFunc("POST /api/truchet/generate", handleTruchetGenerate)
	mux.HandleFunc("POST /api/drainage/generate", handleDrainageGenerate)
	mux.HandleFunc("POST /api/dendrite/generate", handleDendriteGenerate)
	mux.HandleFunc("POST /api/vault/generate", handleVaultGenerate)
	mux.HandleFunc("POST /api/sigil/generate", handleSigilGenerate)
	mux.HandleFunc("POST /api/hive/generate", handleHiveGenerate)
	mux.HandleFunc("POST /api/contour/generate", handleContourGenerate)
	mux.HandleFunc("POST /api/landscape/generate", handleLandscapeGenerate)
	mux.HandleFunc("POST /api/fault/generate", handleFaultGenerate)
	mux.HandleFunc("POST /api/rupture/generate", handleRuptureGenerate)
	mux.HandleFunc("POST /api/containment/generate", handleContainmentGenerate)
	mux.HandleFunc("POST /api/hardware/generate", handleHardwareGenerate)
	mux.HandleFunc("POST /api/void/generate", handleVoidGenerate)
	mux.HandleFunc("POST /api/collision/generate", handleCollisionGenerate)
	mux.HandleFunc("POST /api/pulse/generate", handlePulseGenerate)
	mux.HandleFunc("POST /api/virus/generate", handleVirusGenerate)
	mux.HandleFunc("POST /api/{generator}/open", handleOpen)
	mux.HandleFunc("GET /api/{generator}/examples", handleExamples)
	mux.HandleFunc("GET /examples/{generator}/{name}", handleExamplePicture)
	mux.HandleFunc("POST /api/screen/part", handleScreenPart)
	mux.HandleFunc("POST /api/picture", handlePicture)
	mux.HandleFunc("POST /api/editor/render", handleEditorRender)
	mux.HandleFunc("POST /api/editor/import", handleEditorImport)
	return mux
}

// securityHeaders adds the browser security headers to every response. The
// content security policy lets a page run only the scripts that the server
// serves from its own origin. The pages keep their scripts in web/static and
// have no inline scripts or event handler attributes, so an injected script or
// handler does not run. Inline styles stay allowed, because the pages use
// style elements and attributes.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; connect-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; base-uri 'none'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

// servePage renders a generator page with a new random seed, the page's color
// presets, the default request of the generator's API, and the navigation bar.
// The name of page must match an entry in generatorPages so that the
// navigation bar can mark the current page.
func servePage(w http.ResponseWriter, page *template.Template, presets []colorPreset, defaults any) {
	// The page accepts larger seeds, but a short one is easier to write down.
	seed := rand.Uint32()

	_, views := defaults.(interface{ hasViews() })
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, pageData{
		Seed:       strconv.FormatUint(uint64(seed), 10),
		Presets:    presets,
		Page:       page.Name(),
		Categories: generatorCategories,
		Editor:     editorPage,
		Views:      views,
		Looks:      screenLooks,
		Defaults:   defaults,
	}); err != nil {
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

// serveInSlot waits for a generation slot, calls work, and writes either the
// JSON form of its result or an error to w. If the result has an exported picture,
// serveInSlot writes that file instead. It has no time limit. If the client
// closes the connection, which a page does when the user cancels, serveInSlot stops
// the wait or the work and writes nothing.
func serveInSlot[T any](w http.ResponseWriter, r *http.Request, work func(context.Context) (T, error)) {
	if !generationSlots.Acquire(r.Context()) {
		return
	}
	result, err := runInSlot(r.Context(), work)
	if errors.Is(err, context.Canceled) {
		return
	}
	if err != nil {
		writeJSONError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	if response, ok := any(result).(interface{ exported() *pictureFile }); ok && response.exported() != nil {
		file := response.exported()
		w.Header().Set("Content-Type", file.contentType)
		if _, err := w.Write(file.data); err != nil {
			log.Printf("write picture: %v", err)
		}
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Printf("write generation response: %v", err)
	}
}

// runInSlot calls work and then releases the slot that the caller acquired. The
// deferred call also releases the slot if work panics.
func runInSlot[T any](ctx context.Context, work func(context.Context) (T, error)) (T, error) {
	defer generationSlots.Release()
	return work(ctx)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
