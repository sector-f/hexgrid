package screenimage

import (
	"context"
	"crypto/sha256"
	"fmt"
	"image"
	"slices"
	"sync"

	"github.com/sector-f/hexgrid/cmd/hexgrid/internal/rasterize"
)

// Cache remembers the pixels of the SVGs that were drawn last. The screen effect does not
// change them, so a program that renders the same design with several effects draws each SVG
// only once. A nil Cache remembers nothing. Several goroutines can use a Cache at the same
// time.
type Cache struct {
	// MaxBytes is how much memory the pixels may use.
	MaxBytes int

	mutex sync.Mutex
	// drawings starts with the one that was used last.
	drawings []drawing
}

type drawing struct {
	key     string
	picture image.Image
}

// svg draws an SVG as rasterize.SVG does.
func (c *Cache) svg(ctx context.Context, svg []byte, dpi int) (image.Image, error) {
	return c.draw(svg, fmt.Sprint(dpi), func(svg []byte) (image.Image, error) { return rasterize.SVG(ctx, svg, dpi) })
}

// area draws a part of an SVG as rasterize.Area does.
func (c *Cache) area(ctx context.Context, svg []byte, whole image.Point, area image.Rectangle) (image.Image, error) {
	return c.draw(svg, fmt.Sprint(whole, area), func(svg []byte) (image.Image, error) { return rasterize.Area(ctx, svg, whole, area) })
}

// draw returns the picture that convert makes of an SVG without its glows, or the one that
// the cache remembers. what describes the picture that convert makes.
func (c *Cache) draw(svg []byte, what string, convert func([]byte) (image.Image, error)) (image.Image, error) {
	svg = rasterize.WithoutGlow(svg)
	if c == nil {
		return convert(svg)
	}
	// The metadata of a design records the settings of the effect.
	svg = rasterize.WithoutMetadata(svg)
	key := fmt.Sprintf("%x %s", sha256.Sum256(svg), what)
	if picture := c.get(key); picture != nil {
		return picture, nil
	}
	picture, err := convert(svg)
	if err == nil {
		c.add(drawing{key, picture})
	}
	return picture, err
}

func (c *Cache) get(key string) image.Image {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	i := slices.IndexFunc(c.drawings, func(d drawing) bool { return d.key == key })
	if i < 0 {
		return nil
	}
	d := c.drawings[i]
	c.drawings = slices.Insert(slices.Delete(c.drawings, i, i+1), 0, d)
	return d.picture
}

// add stores a drawing. It forgets the drawings that nobody used for the longest time if
// all of them need too much memory.
func (c *Cache) add(d drawing) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.drawings = slices.Insert(c.drawings, 0, d)
	total := 0
	for i, d := range c.drawings {
		size := d.picture.Bounds().Size()
		if total += 4 * size.X * size.Y; total > c.MaxBytes {
			clear(c.drawings[i:])
			c.drawings = c.drawings[:i]
			break
		}
	}
}
