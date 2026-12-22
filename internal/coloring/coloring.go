// Package coloring gives neighboring areas different colors.
package coloring

// Greedy returns one of the given number of colors, counted from 0, for each of
// count areas. touches reports whether two areas touch. Greedy visits the areas
// in order and gives each the first color that no area before it uses that
// touches it. If there is no such color, the area gets the color that the
// fewest of those areas use.
func Greedy(count, colors int, touches func(a, b int) bool) []int {
	result := make([]int, count)
	for a := range result {
		uses := make([]int, colors)
		for b := range a {
			if touches(a, b) {
				uses[result[b]]++
			}
		}
		for color, n := range uses {
			if n < uses[result[a]] {
				result[a] = color
			}
		}
	}
	return result
}
