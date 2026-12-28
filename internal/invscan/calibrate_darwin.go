package invscan

import (
	"image"
	"math"
)

// The HUD can be inset or scaled independently of the captured window.
// Search in units of the expected cell, including the space for a frame.
const (
	minScale = 0.80
	maxScale = 1.15
	maxInset = 1.35
	maxShift = 1.5
)

// InventoryCrop includes the outermost candidate dividers and the padding
// needed to read the first and last icons. Keep the fractional origin.
func InventoryCrop(w, h int) (image.Rectangle, Grid) {
	g := InventoryGuess(w, h)
	pad := float64(Pad(maxScale*g.Cell) + 2)
	area := image.Rect(
		max(0, int(float64(w)-(float64(g.Cols)+maxInset)*maxScale*g.Cell-pad)),
		max(0, int(g.Y-maxShift*g.Cell-pad)), w,
		min(h, int(math.Ceil(g.Y+(maxShift+float64(g.Rows)*maxScale)*g.Cell+pad))))
	g.X -= float64(area.Min.X)
	g.Y -= float64(area.Min.Y)
	return area, g
}

// FindInventory fits a single square cell size to both sets of dividers.
// Recompute it on each frame so moving between displays, resizing or changing
// UI scale cannot reuse a stale calibration. Shown still checks cell contents.
func FindInventory(pic Img, guess Grid) (Grid, bool) {
	if guess.Cell < 8 || guess.Cols != InventoryCols || guess.Rows != InventoryRows || pic.W == 0 || pic.H == 0 {
		return Grid{}, false
	}
	x := axisEdges(pic, guess, true)
	y := axisEdges(pic, guess, false)
	normalizeEdges(x)
	normalizeEdges(y)
	right := float64(pic.W) // the crop always includes the right edge
	best := 0.0
	var g Grid
	// A step of 1/8 pixel accumulates at most 3/4 pixel of rounding
	// across twelve columns. Both axes must support the same pitch.
	for cell := minScale * guess.Cell; cell <= maxScale*guess.Cell; cell += 0.125 {
		last := right - float64(guess.Cols)*cell
		left, sx := fitDividers(x, guess.Cols, cell, last-maxInset*cell, last-0.08*cell, last-0.5*cell)
		if sx == 0 {
			continue
		}
		top, sy := fitDividers(y, guess.Rows, cell, guess.Y-maxShift*guess.Cell, guess.Y+maxShift*guess.Cell, guess.Y)
		if sy != 0 && sx+sy > best {
			best = sx + sy
			g = Grid{X: left, Y: top, Cell: cell, Cols: guess.Cols, Rows: guess.Rows}
		}
	}
	if best == 0 {
		return Grid{}, false
	}
	last := right - float64(g.Cols)*g.Cell
	g.X = checkEnds(pic, g, x, true, last-maxInset*g.Cell, last-0.08*g.Cell)
	g.Y = checkEnds(pic, g, y, false, guess.Y-maxShift*guess.Cell, guess.Y+maxShift*guess.Cell)
	return g, Shown(pic, g)
}

// Suppress texture and cap isolated bright edges so one item outline
// cannot outweigh a repeating pattern of fainter dividers.
func normalizeEdges(edge []float64) {
	var sum float64
	for _, v := range edge {
		sum += v
	}
	floor := sum/float64(len(edge)) + 3
	for i, v := range edge {
		edge[i] = v / (v + floor)
	}
}

func fitDividers(edge []float64, count int, cell, lo, hi, preferred float64) (start, best float64) {
	lo = math.Ceil(max(0, lo))
	hi = min(hi, float64(len(edge))-float64(count)*cell)
	for s := lo; s <= hi; s++ {
		score := 0.0
		hits := 0
		for i := 1; i < count; i++ {
			p := s + float64(i)*cell
			j := int(p)
			v := edge[j] + (edge[j+1]-edge[j])*(p-float64(j))
			if v > 0.58 {
				hits++
			}
			score += v
		}
		// Require at least 8 of 11 column and 3 of 4 row dividers.
		if hits*10 < (count-1)*7 {
			continue
		}
		// Prefer visible borders to a fit shifted by one whole row or column.
		score += 0.6 * (edge[int(s)] + edge[min(len(edge)-1, int(s+float64(count)*cell))])
		score -= 0.18 * math.Abs(s-preferred) / cell
		if score > best {
			best, start = score, s
		}
	}
	return
}

// When a border is faint, the dividers one row or column away can look
// just as convincing. Check that the perpendicular lines run through both
// ends of the candidate grid, even for an inventory with no empty cells.
func checkEnds(pic Img, g Grid, edge []float64, across bool, lo, hi float64) float64 {
	start, count := g.X, g.Cols
	if !across {
		start, count = g.Y, g.Rows
	}
	best, at := 0.0, start
	for _, shift := range []float64{0, -g.Cell, g.Cell} {
		near := start + shift
		origin, score := fitDividers(edge, count, g.Cell, max(lo, near-2), min(hi, near+2), start)
		if score == 0 {
			continue
		}
		for _, offset := range []int{0, count - 1} {
			end := g
			p := origin + float64(offset)*g.Cell
			first, n := g.Y, g.Rows
			if across {
				end.X, end.Cols = p, 1
			} else {
				end.Y, end.Rows = p, 1
				first, n = g.X, g.Cols
			}
			cross := axisEdges(pic, end, !across)
			normalizeEdges(cross)
			for i := 1; i < n; i++ {
				k := int(math.Round(first + float64(i)*g.Cell))
				score += max(cross[k-1], cross[k], cross[k+1]) / float64(n-1)
			}
		}
		if score > best {
			best, at = score, origin
		}
	}
	return at
}
