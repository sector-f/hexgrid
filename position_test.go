package hexgrid

import "testing"

func TestGridPositionAddAndSub(t *testing.T) {
	a, b := GridPosition{Q: 3, R: -2}, GridPosition{Q: -1, R: 5}
	if got, want := a.Add(b), (GridPosition{Q: 2, R: 3}); got != want {
		t.Errorf("%v.Add(%v) = %v, want %v", a, b, got, want)
	}
	if got, want := a.Sub(b), (GridPosition{Q: 4, R: -7}); got != want {
		t.Errorf("%v.Sub(%v) = %v, want %v", a, b, got, want)
	}
}

func TestGridPositionDistanceTo(t *testing.T) {
	tests := []struct {
		name string
		a, b GridPosition
		want int
	}{
		{name: "same cell", want: 0},
		{name: "one step along q", b: GridPosition{Q: 1}, want: 1},
		{name: "one step along r", b: GridPosition{R: 1}, want: 1},
		{name: "one diagonal step", b: GridPosition{Q: -1, R: 1}, want: 1},
		{name: "multiple steps", b: GridPosition{Q: 3, R: -2}, want: 3},
		{name: "distance is translation invariant", a: GridPosition{Q: -4, R: 3}, b: GridPosition{Q: -2, R: 1}, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.DistanceTo(tt.b); got != tt.want {
				t.Errorf("%v.DistanceTo(%v) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
			if got := tt.b.DistanceTo(tt.a); got != tt.want {
				t.Errorf("%v.DistanceTo(%v) = %d, want %d", tt.b, tt.a, got, tt.want)
			}
		})
	}
}
