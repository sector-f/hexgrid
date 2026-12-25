//go:build ignore

// This program makes the examples that the generator pages offer. For each generator
// it reads the SVGs in generators/<name>/examples, and it writes their titles and
// settings to <name>.json and a small picture of each one to <name>/.
//
// Run it from any directory inside the repository after the examples change:
//
//	go run ./cmd/hexgrid/internal/servecmd/web/examples/generate.go
//
// It needs rsvg-convert.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
)

// width is the width of the pictures in pixels, which is almost twice the width of an example
// in the panel.
const width = 300

var (
	metadata = regexp.MustCompile(`(?s)<metadata id="hexgrid-generation">(.*?)</metadata>`)
	link     = regexp.MustCompile(`!\[([^\]]*)\]\(([^)]*)\.svg\)`)
)

type example struct {
	Name  string `json:"name"`
	Title string `json:"title"`
	// Metadata is JSON text, because JavaScript would round a large seed if the metadata
	// were a part of the list.
	Metadata string `json:"metadata"`
}

func main() {
	log.SetFlags(0)
	root, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		log.Fatal("find the repository: ", err)
	}
	if err := os.Chdir(strings.TrimSpace(string(root))); err != nil {
		log.Fatal(err)
	}
	directories, err := filepath.Glob("generators/*/examples")
	if err != nil {
		log.Fatal(err)
	}
	for _, directory := range directories {
		if err := generate(directory, "cmd/hexgrid/internal/servecmd/web/examples"); err != nil {
			log.Fatalf("%s: %v", directory, err)
		}
	}
}

func generate(directory, output string) error {
	generator := filepath.Base(filepath.Dir(directory))
	files, err := filepath.Glob(directory + "/*.svg")
	if err != nil {
		return err
	}
	// The README has the titles, and it lists the examples in the order that suits a
	// reader.
	readme, err := os.ReadFile(directory + "/README.md")
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	titles := map[string]string{}
	var order []string
	for _, match := range link.FindAllStringSubmatch(string(readme), -1) {
		titles[match[2]] = match[1]
		order = append(order, match[2])
	}
	position := func(name string) int {
		if i := slices.Index(order, name); i >= 0 {
			return i
		}
		return len(order)
	}
	slices.SortStableFunc(files, func(a, b string) int { return position(base(a)) - position(base(b)) })

	pictures := filepath.Join(output, generator)
	if err := os.RemoveAll(pictures); err != nil {
		return err
	}
	if err := os.MkdirAll(pictures, 0o755); err != nil {
		return err
	}
	examples := make([]example, len(files))
	failures := make([]error, len(files))
	slots := make(chan struct{}, runtime.NumCPU())
	var wait sync.WaitGroup
	for i, file := range files {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			examples[i], failures[i] = convert(file, titles[base(file)], pictures)
		})
	}
	wait.Wait()
	for i, err := range failures {
		if err != nil {
			return fmt.Errorf("%s: %w", files[i], err)
		}
	}
	encoded, err := json.MarshalIndent(examples, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(output, generator+".json"), append(encoded, '\n'), 0o644)
}

func base(file string) string { return strings.TrimSuffix(filepath.Base(file), ".svg") }

// convert returns the example of an SVG and writes its picture.
func convert(file, title, pictures string) (example, error) {
	name := base(file)
	svg, err := os.ReadFile(file)
	if err != nil {
		return example{}, err
	}
	match := metadata.FindSubmatch(svg)
	if match == nil {
		return example{}, fmt.Errorf("the SVG has no settings")
	}
	if title == "" {
		// Leave out the number at the start of the name.
		title = strings.ReplaceAll(strings.TrimLeft(name, "0123456789-"), "-", " ")
	}

	command := exec.Command("rsvg-convert", "--width", fmt.Sprint(width), "--keep-aspect-ratio", "--unlimited", file)
	command.Stderr = os.Stderr
	rendered, err := command.Output()
	if err != nil {
		return example{}, fmt.Errorf("rsvg-convert: %w", err)
	}
	picture, err := png.Decode(bytes.NewReader(rendered))
	if err != nil {
		return example{}, err
	}
	// JPEG has no transparency, so the picture gets the background of the preview.
	flat := image.NewRGBA(picture.Bounds())
	draw.Draw(flat, flat.Bounds(), image.NewUniform(color.RGBA{0x0b, 0x0b, 0x12, 0xff}), image.Point{}, draw.Src)
	draw.Draw(flat, flat.Bounds(), picture, picture.Bounds().Min, draw.Over)
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, flat, &jpeg.Options{Quality: 65}); err != nil {
		return example{}, err
	}
	return example{Name: name, Title: title, Metadata: html.UnescapeString(string(match[1]))}, os.WriteFile(filepath.Join(pictures, name+".jpg"), encoded.Bytes(), 0o644)
}
