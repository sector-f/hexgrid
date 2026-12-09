package pcb

import "testing"

// BenchmarkGenerate measures complete generation at three sizes. Run it with:
//
//	go test ./generators/pcb -run '^$' -bench Generate -benchmem
func BenchmarkGenerate(b *testing.B) {
	sizes := []struct {
		name string
		edit func(*Options)
	}{
		{"small", func(*Options) {}},
		{"medium", func(o *Options) {
			o.ComponentCount, o.ClusterCount = 150, 8
			o.Width, o.Height = 20, 16
		}},
		{"large", func(o *Options) {
			o.ComponentCount, o.ClusterCount = 400, 8
			o.Width, o.Height = 32, 26
			o.PowerSourceSpacing = PowerSourceSpacingAdjacent
		}},
	}
	for _, size := range sizes {
		b.Run(size.name, func(b *testing.B) {
			opts := DefaultOptions()
			size.edit(&opts)
			opts.Seed, opts.SeedSet = 42, true

			for b.Loop() {
				if _, _, _, err := Generate(opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
