package servecmd

import (
	"embed"
	"io/fs"
	"net/http"
)

// exampleFiles holds the examples that the generator pages offer: the titles and
// settings of each generator's examples in <generator>.json, and a small picture of
// each one in <generator>/. The program web/examples/generate.go makes them from the SVGs
// in generators/<generator>/examples.
//
//go:embed web/examples/*.json web/examples/*/*.jpg
var exampleFiles embed.FS

// handleExamples returns the list of a generator's examples. Each one has the metadata of
// its SVG, which the page opens like that of any other SVG.
func handleExamples(w http.ResponseWriter, r *http.Request) {
	name := "web/examples/" + r.PathValue("generator") + ".json"
	if _, err := fs.Stat(exampleFiles, name); err != nil && settingsReaders[r.PathValue("generator")] != nil {
		// Not every generator has examples.
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("[]"))
		return
	}
	http.ServeFileFS(w, r, exampleFiles, name)
}

// handleExamplePicture serves the picture of an example.
func handleExamplePicture(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, exampleFiles, "web/examples/"+r.PathValue("generator")+"/"+r.PathValue("name"))
}
