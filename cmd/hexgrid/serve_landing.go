package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed landing.html
var landingHTML string

// cardImages holds the backgrounds of the landing page's cards. The script
// images/generate.sh creates them with the hexgrid program.
//
//go:embed images/*.svg
var cardImages embed.FS

var landingTemplate = template.Must(template.New("landing").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
}).Parse(landingHTML))

// generatorPage describes one generator page for the landing page and for the
// navigation bar at the top of every generator page.
type generatorPage struct {
	// Name is the page's path without the leading slash. It is also the name
	// of the page's template and the base name of its card image in images/.
	Name string
	// Title is the generator's short name, which the landing page and the
	// navigation bar display.
	Title string
	// Description is the one-sentence summary on the landing page's card.
	Description string
	// Color is the card's highlight color in the form #rrggbb. It matches the
	// accent color of the card image.
	Color string
}

// generatorPages lists the generator pages in the order that the landing page
// and the navigation bar show them.
var generatorPages = []generatorPage{
	{Name: "circuit", Title: "Circuit", Color: "#2bd9e6", Description: "Hexagonal components joined by traces that end at hollow terminal pads."},
	{Name: "pcb", Title: "PCB", Color: "#ff6ad5", Description: "Rows of power sources that feed clusters of components across a board."},
	{Name: "district", Title: "District", Color: "#ff6a3d", Description: "A city map of districts, each filled with buildings and streets in its own style."},
	{Name: "truchet", Title: "Truchet", Color: "#ff3fb4", Description: "Hexagonal tiles whose arcs join into long, non-crossing curves and loops."},
	{Name: "drainage", Title: "Drainage", Color: "#f7e65c", Description: "A terrain whose runoff collects into branching channels and glowing main stems."},
	{Name: "vault", Title: "Vault", Color: "#39d0ff", Description: "Walled data vaults with mazes inside them and an intrusion route that breaks in."},
	{Name: "sigil", Title: "Sigil", Color: "#ff2e63", Description: "Symmetric emblems of interconnected hexagons, with optional corruption and breaches."},
}

func handleLandingPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := landingTemplate.Execute(w, generatorPages); err != nil {
		log.Printf("render landing template: %v", err)
	}
}

// handleCardImage serves one of the landing page's card images. The {name}
// wildcard cannot contain a slash, so the handler serves only the files in
// images/, and it responds with 404 if no image has the name.
func handleCardImage(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, cardImages, "images/"+r.PathValue("name"))
}
