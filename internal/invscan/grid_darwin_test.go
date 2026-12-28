package invscan

import (
	"image"
	"math"
	"math/rand"
	"testing"
)

// On a 3456x2168 frame the 12 columns end near x=3368 instead of
// x=3423. An off-by-one column can still pass Shown on a full bag.
func TestMacInventoryCalibration(t *testing.T) {
	for _, tc := range []struct {
		name       string
		w, h       int
		x, y, cell float64
	}{
		{"retina", 3456, 2168, 2100, 1184, 105.6},
		{"scaled", 1728, 1084, 1050, 592, 52.8},
		{"standard", 1920, 1080, 1272, 590.5, 52.65},
		{"windowed", 1440, 932, 905, 546, 42.4},
		{"letterboxed", 1728, 1118, 1145, 604, 47.38},
		{"ultrawide", 3440, 1440, 2588, 705, 64.9},
		{"large UI", 2560, 1440, 1583, 755, 77.4},
		{"small", 1280, 720, 833, 400, 34.9},
	} {
		t.Run(tc.name, func(t *testing.T) {
			guess := InventoryGuess(tc.w, tc.h)
			want := Grid{X: tc.x, Y: tc.y, Cell: tc.cell, Cols: InventoryCols, Rows: InventoryRows}
			pic := solid(tc.w, tc.h, 12, 12, 13)
			for row := 0; row < want.Rows; row++ {
				for col := 0; col < want.Cols; col++ {
					rect := want.Rect(col, row)
					for y := rect.Min.Y; y < rect.Max.Y; y++ {
						for x := rect.Min.X; x < rect.Max.X; x++ {
							i := (y*pic.W + x) * 3
							if x == rect.Min.X || y == rect.Min.Y {
								copy(pic.Pix[i:], []float32{70, 58, 40})
							} else if col >= 3 {
								copy(pic.Pix[i:], []float32{18, 22, 64})
							}
						}
					}
				}
			}
			check := func(name string, shot Img, local Grid, origin image.Point) {
				t.Helper()
				g, shown := FindInventory(shot, local)
				g.X += float64(origin.X)
				g.Y += float64(origin.Y)
				last := g.Rect(InventoryCols-1, InventoryRows-1).Max
				corner := want.Rect(InventoryCols-1, InventoryRows-1).Max
				if !shown || math.Abs(g.X-want.X) > 2 || math.Abs(g.Y-want.Y) > 2 ||
					math.Abs(float64(last.X-corner.X)) > 2 || math.Abs(float64(last.Y-corner.Y)) > 2 {
					t.Errorf("%s shown=%v aligned=%+v want=%+v", name, shown, g, want)
				}
			}
			check("manual", pic, guess, image.Point{})
			area, local := InventoryCrop(tc.w, tc.h)
			check("automatic", pic.crop(area), local, area.Min)
		})
	}
}

// A loading screen or the game world can be dark or blue enough to pass
// cell colour checks. Without two sets of dividers they cannot calibrate.
func TestMacInventoryRejectsNonGrids(t *testing.T) {
	area, local := InventoryCrop(1280, 720)
	w, h := area.Dx(), area.Dy()
	for name, pic := range map[string]Img{
		"loading": solid(w, h, 0, 0, 0),
		"blue":    solid(w, h, 18, 22, 64),
		"noise":   noise(rand.New(rand.NewSource(27)), w, h),
		"clipped": solid(w/2, h, 18, 22, 64),
		"blank":   {},
	} {
		if g, ok := FindInventory(pic, local); ok {
			t.Errorf("%s matched %+v", name, g)
		}
	}
	striped := solid(w, h, 18, 22, 64)
	for i := 1; i < local.Cols; i++ {
		x := local.Rect(i, 0).Min.X
		for y := 0; y < h; y++ {
			copy(striped.Pix[(y*w+x)*3:], []float32{100, 100, 100})
		}
	}
	if _, ok := FindInventory(striped, local); ok {
		t.Fatal("accepted vertical stripes without rows")
	}
}
