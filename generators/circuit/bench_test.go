package circuit

import "testing"

// BenchmarkGenerate measures complete generation at three sizes. Run it with:
//
//	go test ./generators/circuit -run '^$' -bench Generate -benchmem
func BenchmarkGenerate(b *testing.B) {
	sizes := []struct {
		name          string
		components    int
		width, height float64
	}{
		{"small", 18, 10, 8},
		{"medium", 60, 18, 15},
		{"large", 150, 29, 23},
	}
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			opts := DefaultOptions()
			opts.ComponentCount = size.components
			// The default options request one connection per component.
			opts.Connections = size.components
			opts.Width, opts.Height = size.width, size.height
			opts.Seed, opts.SeedSet = 42, true

			for b.Loop() {
				if _, _, _, err := Generate(opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
