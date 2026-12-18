package servecmd

import (
	"embed"
	"html/template"
	"log"
	"net/http"
)

//go:embed web/landing.html
var landingHTML string

// cardImages holds the backgrounds of the landing page's cards. The script
// web/images/generate.sh creates them with the hexgrid program.
//
//go:embed web/images/*.svg
var cardImages embed.FS

// staticFiles holds the scripts of the pages. Each script is an ES module,
// except buttons.js, which is a classic script that runs before the first paint.
//
//go:embed web/static/*.js
var staticFiles embed.FS

var landingTemplate = template.Must(template.New("landing").Parse(landingHTML))

// generatorPage describes one generator page, or the editor, for the landing
// page and for the navigation bar at the top of every page.
type generatorPage struct {
	// Name is the page's path without the leading slash. It is also the name
	// of the page's template and the base name of its card image in web/images/.
	Name string
	// Title is the generator's short name, which the landing page and the
	// navigation bar display.
	Title string
	// Description is the short summary on the landing page's card.
	Description string
	// Color is the card's highlight color in the form #rrggbb. It matches the
	// --accent color of the generator's page, which the page's navigation bar
	// also uses.
	Color string
}

// generatorPages lists the generator pages in the order that the landing page
// and the navigation bar show them.
var generatorPages = []generatorPage{
	{Name: "circuit", Title: "Circuit", Color: "#d2915c", Description: "Traces wire hexagonal components together and end in little terminal pads."},
	{Name: "pcb", Title: "PCB", Color: "#d2915c", Description: "Power contacts line the top and bottom of the board and feed the clusters of components between them."},
	{Name: "motherboard", Title: "Motherboard", Color: "#6cc04a", Description: "Clusters of components spread across the whole board, and each cluster draws power from the nearest edge."},
	{Name: "district", Title: "District", Color: "#e0399a", Description: "Every district on this city map gets a street grid, a central hub, an industrial zone, or a park."},
	{Name: "truchet", Title: "Truchet", Color: "#20c4b0", Description: "Each tile's arcs line up with its neighbors' arcs, so the curves wander across the whole canvas."},
	{Name: "drainage", Title: "Drainage", Color: "#4c9be8", Description: "Rain falls on random terrain and runs off the edge of the canvas in rivers, and the generator lights up the biggest ones."},
	{Name: "dendrite", Title: "Dendrite", Color: "#a66cff", Description: "Branching trees grow out from their roots and look like lightning, coral, roots, or nerve cells."},
	{Name: "vault", Title: "Vault", Color: "#3ddc97", Description: "Hexagonal vaults with mazes between their walls and a highlighted route that shows how someone broke in."},
	{Name: "sigil", Title: "Sigil", Color: "#f2c14e", Description: "Hexagons and traces form a symmetric emblem, like a seal or a patch. You can corrupt it if symmetry gets boring."},
	{Name: "hive", Title: "Hive", Color: "#f2b035", Description: "Clusters of honeycomb grow across the canvas and ribbons of traces wire them together."},
	{Name: "contour", Title: "Contour", Color: "#3df2ff", Description: "Rivers carve valleys into a random landscape, and the map shows its land and sea as contour lines or halftone dots."},
	{Name: "landscape", Title: "Landscape", Color: "#8c7bff", Description: "A camera looks across mountains, lakes, and sea, and the view comes out as a halftone print with haze and a setting sun."},
	{Name: "fault", Title: "Fault", Color: "#ff4d6d", Description: "Fractures burst from impact points and tear through a perfectly regular substrate, severing every trace in their way."},
	{Name: "pulse", Title: "Pulse", Color: "#ff4d6d", Description: "Hexagonal ripples spread from several emitters, merge where they meet in phase, and tear apart where they meet out of phase."},
	{Name: "virus", Title: "Virus", Color: "#e01b24", Description: "A virus escapes from one workstation and spreads through a simulated network, and its front glows as it moves from subnet to subnet."},
}

// editorPage describes the editor. The landing page and the navigation bar
// show it apart from the generators, because it is not a generator.
var editorPage = generatorPage{Name: "editor", Title: "Editor", Color: "#2bd9e6", Description: "Place components on the grid, wire them together with traces, and open the generators' designs to change them."}

// landingData is the data of the landing page's template.
type landingData struct {
	Generators []generatorPage
	Editor     generatorPage
}

func handleLandingPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := landingTemplate.Execute(w, landingData{Generators: generatorPages, Editor: editorPage}); err != nil {
		log.Printf("render landing template: %v", err)
	}
}

// handleCardImage serves one of the landing page's card images. The {name}
// wildcard cannot contain a slash, so the handler serves only the files in
// web/images/, and it responds with 404 if no image has the name.
func handleCardImage(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, cardImages, "web/images/"+r.PathValue("name"))
}

// handleStatic serves one of the pages' scripts. Like handleCardImage, it
// serves only the files in web/static/, and it responds with 404 if no script
// has the name.
func handleStatic(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, staticFiles, "web/static/"+r.PathValue("name"))
}
