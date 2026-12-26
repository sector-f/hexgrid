package screenimage

import (
	"image"
	"math"
	"runtime"
	"sync"
)

// linear holds the amount of light of each value of a color, from 0 to 1.
var linear = func() (table [256]float32) {
	for i := range table {
		table[i] = float32(math.Pow(float64(i)/255, 2.2))
	}
	return table
}()

// encodeTable holds the value of a color for an amount of light. Its index is the square
// root of the amount, so that dark colors have as many steps as bright ones.
var encodeTable = func() (table [4096]uint8) {
	for i := range table {
		light := math.Pow(float64(i)/float64(len(table)-1), 2)
		table[i] = uint8(math.Round(255 * math.Pow(light, 1/2.2)))
	}
	return table
}()

func encodeLight(light float32) uint8 {
	root := math.Sqrt(float64(min(max(light, 0), 1)))
	return encodeTable[int(root*float64(len(encodeTable)-1)+0.5)]
}

// weights lists the pixels that a pixel of a smaller picture consists of: the first one,
// and the share of each one.
type weights struct {
	first  int
	shares []float32
}

// shrinkWeights returns the weights for each of the to pixels that a row of from pixels
// becomes. The share of a pixel is how much of the new pixel it covers, so the picture keeps
// all of its light.
func shrinkWeights(from, to int) []weights {
	scale := float64(from) / float64(to)
	result := make([]weights, to)
	for i := range result {
		start, end := float64(i)*scale, float64(i+1)*scale
		first := int(start)
		last := min(int(math.Ceil(end-1e-9)), from) - 1
		shares := make([]float32, last-first+1)
		for j := range shares {
			left, right := max(start, float64(first+j)), min(end, float64(first+j+1))
			shares[j] = float32((right - left) / scale)
		}
		result[i] = weights{first, shares}
	}
	return result
}

// Shrink returns an opaque picture at a smaller size. It mixes the light of the pixels
// instead of their values, so thin bright lines keep their brightness.
func Shrink(picture *image.RGBA, size image.Point) *image.RGBA {
	from := picture.Bounds()
	if from.Size() == size {
		return picture
	}
	columns, rows := shrinkWeights(from.Dx(), size.X), shrinkWeights(from.Dy(), size.Y)
	result := image.NewRGBA(image.Rectangle{Max: size})
	// Each worker shrinks a band of rows at a time, which keeps the memory small.
	const band = 32
	bands := make(chan int)
	var wait sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wait.Go(func() {
			sums := make([]float32, 3*size.X)
			for top := range bands {
				bottom := min(top+band, size.Y)
				first := rows[top].first
				last := rows[bottom-1].first + len(rows[bottom-1].shares)
				narrow := make([]float32, (last-first)*3*size.X)
				for y := first; y < last; y++ {
					shrinkRow(narrow[(y-first)*3*size.X:], picture.Pix[y*picture.Stride:], columns)
				}
				for y := top; y < bottom; y++ {
					clear(sums)
					for j, share := range rows[y].shares {
						row := narrow[(rows[y].first+j-first)*3*size.X:]
						for i := range sums {
							sums[i] += share * row[i]
						}
					}
					out := result.Pix[y*result.Stride:]
					for x := range size.X {
						out[4*x], out[4*x+1], out[4*x+2] = encodeLight(sums[3*x]), encodeLight(sums[3*x+1]), encodeLight(sums[3*x+2])
						out[4*x+3] = 255
					}
				}
			}
		})
	}
	for top := 0; top < size.Y; top += band {
		bands <- top
	}
	close(bands)
	wait.Wait()
	return result
}

// shrinkRow writes the light of a narrower row of pixels to out.
func shrinkRow(out []float32, pixels []uint8, columns []weights) {
	for x, column := range columns {
		var red, green, blue float32
		for j, share := range column.shares {
			pixel := pixels[4*(column.first+j):]
			red += share * linear[pixel[0]]
			green += share * linear[pixel[1]]
			blue += share * linear[pixel[2]]
		}
		out[3*x], out[3*x+1], out[3*x+2] = red, green, blue
	}
}
