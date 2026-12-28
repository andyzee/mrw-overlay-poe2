//go:build !darwin

package invscan

import "image"

// InventoryCrop returns the automatic scan area and the guess relative to it.
func InventoryCrop(w, h int) (image.Rectangle, Grid) {
	g := InventoryGuess(w, h)
	margin := g.Cell * 0.3
	area := image.Rect(int(g.X-margin), int(g.Y-margin),
		int(g.X+float64(g.Cols)*g.Cell+margin), int(g.Y+float64(g.Rows)*g.Cell+margin))
	g.X, g.Y = margin, margin
	return area, g
}

func FindInventory(pic Img, guess Grid) (Grid, bool) {
	g := Align(pic, guess)
	return g, Shown(pic, g)
}
