//go:build windows

package overlay

import (
	"runtime"
	"testing"
	"unsafe"
)

// TestCopyArea copies part of a drawing whose every pixel is known: rows top
// down, blue first, opaque, from the area's own corner.
func TestCopyArea(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const w, h = 97, 61
	dc, _, _ := procCreateCompatibleDC.Call(0)
	if dc == 0 {
		t.Fatal("no device context")
	}
	defer procDeleteDC.Call(dc)
	info := bitmapInfo{width: w, height: -h, planes: 1, bitCount: 32}
	info.size = uint32(unsafe.Offsetof(info.colors))
	var bits unsafe.Pointer
	bmp, _, err := procCreateDIBSection.Call(dc, uintptr(unsafe.Pointer(&info)), dibRGBColors, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 {
		t.Fatal(err)
	}
	defer procDeleteObject.Call(bmp)
	old, _, _ := procSelectObject.Call(dc, bmp)
	defer procSelectObject.Call(dc, old)
	drawn := unsafe.Slice((*[4]byte)(bits), w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			drawn[y*w+x] = [4]byte{byte(x), byte(y), byte(x + 3*y), 0}
		}
	}

	area := rect{Left: 11, Top: 7, Right: 90, Bottom: 58}
	pixels, err := copyArea(dc, area)
	if err != nil {
		t.Fatal(err)
	}
	aw, ah := int(area.width()), int(area.height())
	if len(pixels) != aw*ah*4 {
		t.Fatalf("%d bytes for %dx%d", len(pixels), aw, ah)
	}
	for y := 0; y < ah; y++ {
		for x := 0; x < aw; x++ {
			sx, sy := x+int(area.Left), y+int(area.Top)
			got := [4]byte(pixels[(y*aw+x)*4:])
			if want := [4]byte{byte(sx), byte(sy), byte(sx + 3*sy), 255}; got != want {
				t.Fatalf("pixel %d,%d: %v, want %v", x, y, got, want)
			}
		}
	}

	if _, err := copyArea(dc, rect{Left: 5, Top: 5, Right: 5, Bottom: 9}); err == nil {
		t.Error("an empty area was copied")
	}
}

// TestCaptureScreenKeepsNoHandles reads the screen many times over: every
// device context and bitmap is given back.
func TestCaptureScreenKeepsNoHandles(t *testing.T) {
	area := rect{Right: 64, Bottom: 48}
	if _, err := captureScreen(area); err != nil {
		t.Skipf("no screen to read: %v", err)
	}
	process, _, _ := kernel32.NewProc("GetCurrentProcess").Call()
	objects := func() int {
		n, _, _ := user32.NewProc("GetGuiResources").Call(process, 0) // GR_GDIOBJECTS
		return int(n)
	}
	before := objects()
	for i := 0; i < 200; i++ {
		if _, err := captureScreen(area); err != nil {
			t.Fatal(err)
		}
	}
	if after := objects(); after > before+10 {
		t.Errorf("GDI objects %d before, %d after 200 reads", before, after)
	}
}
