package app

import (
	"image"
	"testing"
	"time"

	"poe2filter/internal/invscan"
)

func TestMacInventoryResize(t *testing.T) {
	var st autoScanState
	// The same crop-relative coordinates are possible on an ultrawide
	// display with the same height, even though the window has changed.
	_, g := invscan.InventoryCrop(1920, 1080)
	first := image.Rect(0, 0, 1920, 1080)
	st.prepareFrame(first)
	if st.settled(g) {
		t.Fatal("one frame settled")
	}
	st.prepareFrame(first)
	if !st.settled(g) {
		t.Fatal("two identical frames did not settle")
	}
	st.cell = 53
	gold := int64(10)
	st.gold, st.goldAt = &gold, time.Now()
	st.last = map[string]int{"a": 1}
	st.after = map[string]int{"a": 3}
	st.prepareFrame(image.Rect(-2560, 0, 0, 1080))
	if st.settled(g) || st.last != nil || st.cell != 0 || st.gold != nil || !st.goldAt.IsZero() {
		t.Fatal("stale reads after changing displays")
	}
	if st.after["a"] != 3 || !st.settled(g) {
		t.Fatal("lost the pending map or failed to settle again")
	}
}
