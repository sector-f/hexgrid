// Package latticepath contains repository-internal helpers for paths of
// neighboring positions on the hexagonal lattice. The generators share them.
package latticepath

import "github.com/sector-f/hexgrid"

// Directions lists the six neighbor offsets in axial coordinates. Each
// direction is 60 degrees from the directions beside it in the list, so
// Directions[(i+3)%6] is the opposite of Directions[i].
var Directions = [6]hexgrid.GridPosition{
	{Q: 1, R: 0},
	{Q: 0, R: 1},
	{Q: -1, R: 1},
	{Q: -1, R: 0},
	{Q: 0, R: -1},
	{Q: 1, R: -1},
}

// Direction returns Directions[i], and it accepts any integer i, including a
// negative one.
func Direction(i int) hexgrid.GridPosition {
	return Directions[((i%6)+6)%6]
}

// DirectionIndex returns the index in Directions of the offset d. It reports
// false if d is not the offset between two neighboring positions.
func DirectionIndex(d hexgrid.GridPosition) (int, bool) {
	for i, direction := range Directions {
		if direction == d {
			return i, true
		}
	}
	return 0, false
}

// CompressPath returns the waypoints of a path of neighboring positions for a
// hexgrid.GridTrace. The result omits the first position, which is the trace's
// start, and keeps only the positions where the path turns and its last
// position.
func CompressPath(path []hexgrid.GridPosition) []hexgrid.GridPosition {
	var waypoints []hexgrid.GridPosition
	for i := 1; i < len(path); i++ {
		last := i == len(path)-1
		if last || path[i].Sub(path[i-1]) != path[i+1].Sub(path[i]) {
			waypoints = append(waypoints, path[i])
		}
	}
	return waypoints
}
