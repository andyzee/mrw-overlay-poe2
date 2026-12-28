package app

import (
	"image"
	"image/color"
	"image/draw"
	"testing"

	"poe2filter/internal/invscan"
)

// The stash panel is found where the game shows it: at the left edge with
// mouse and keyboard, further right with a controller, where the other
// layout's place holds a part of the same slots.
func TestStashTabsInBothLayouts(t *testing.T) {
	const height, side, step = 1080, 52, 58
	shot := func(left, top int) *image.RGBA {
		pic := image.NewRGBA(image.Rect(0, 0, 1344, height)) // 70% of 1920
		fill := func(r image.Rectangle, c color.RGBA) {
			draw.Draw(pic, r, image.NewUniform(c), image.Point{}, draw.Src)
		}
		fill(pic.Bounds(), color.RGBA{22, 22, 24, 255})
		for r := range 5 {
			for c := range 10 {
				slot := image.Rect(left+c*step, top+r*step, left+c*step+side, top+r*step+side)
				fill(slot, color.RGBA{5, 5, 32, 255})
				fill(slot.Inset(side/4), color.RGBA{200, 120, 60, 255})
			}
		}
		return pic
	}
	for _, layout := range []struct {
		name      string
		left, top int
		want      image.Rectangle
	}{
		{"mouse and keyboard", 20, 140, invscan.StashArea(height)},
		{"controller", 256, 196, invscan.StashAreaPad(height)},
	} {
		tabs := stashTabs(shot(layout.left, layout.top), height, invscan.Plain)
		if len(tabs) == 0 {
			t.Fatalf("%s: no tab found", layout.name)
		}
		if tab := tabs[0]; tab.area != layout.want || tab.sure != 50 {
			t.Errorf("%s: %d slots at %v, want 50 at %v", layout.name, tab.sure, tab.area, layout.want)
		}
		first := tabs[0].slots[0].Add(tabs[0].area.Min)
		if d := first.Min.Sub(image.Pt(layout.left, layout.top)); d.X < -2 || d.X > 2 || d.Y < -2 || d.Y > 2 {
			t.Errorf("%s: the first slot is at %v, want %d, %d", layout.name, first, layout.left, layout.top)
		}
	}
}
