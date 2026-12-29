package overlay

/*
#cgo CFLAGS: -fblocks
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics -framework ScreenCaptureKit -framework Vision -framework CoreImage -framework CoreMedia
#include "scan_darwin.h"
*/
import "C"

import (
	"encoding/json"
	"errors"
	"image"
	"math"
	"sync/atomic"
	"unsafe"
)

// These handles identify the foreground game process only, never an NSWindow.
func ForegroundWindow() uintptr     { return uintptr(C.frontGamePID()) }
func IsGameWindow(pid uintptr) bool { return pid != 0 && pid == ForegroundWindow() }
func MacGameRunning() bool          { return bool(C.gameRunning()) }
func MacScreenReady() bool          { return bool(C.captureReady()) }
func RequestMacScreen() bool        { return bool(C.requestCapture()) }

func frameRect(f C.GameFrame, scale int) image.Rectangle {
	r := f.frame
	x, y := int(r.origin.x), int(r.origin.y)
	return image.Rect(x*scale, y*scale, (x+int(r.size.width))*scale, (y+int(r.size.height))*scale)
}

// AppKit positions panels in points. All scan and cursor geometry is in
// backing pixels at the game's scale, including on a secondary display.
func MacWindowBounds(pid int) image.Rectangle {
	return frameRect(C.gameFrame(C.pid_t(pid)), 1)
}
func currentFrame() C.GameFrame { return C.gameFrame(C.frontGamePID()) }
func GameClient() (image.Rectangle, bool) {
	f := currentFrame()
	r := frameRect(f, int(f.scale))
	return r, f.window != 0 && !r.Empty()
}
func CursorPosition() (int, int, bool) {
	f := currentFrame()
	p := C.cursorPoint()
	scale := float64(f.scale)
	if f.window == 0 || math.IsNaN(float64(p.x)) {
		return 0, 0, false
	}
	return int(math.Round(float64(p.x) * scale)), int(math.Round(float64(p.y) * scale)), true
}
func MoveCursor(int, int) bool { return false }
func LeftButtonDown() bool {
	return bool(C.CGEventSourceButtonState(C.kCGEventSourceStateCombinedSessionState, 0))
}
func MouseButtonDown() bool {
	return LeftButtonDown() || bool(C.CGEventSourceButtonState(C.kCGEventSourceStateCombinedSessionState, 1)) ||
		bool(C.CGEventSourceButtonState(C.kCGEventSourceStateCombinedSessionState, 2))
}
func EscapeDown() bool {
	return bool(C.CGEventSourceKeyState(C.kCGEventSourceStateCombinedSessionState, 53))
}
func ClickOrEscape() bool { return MouseButtonDown() || EscapeDown() }

// ScreenCaptureKit already excludes every other window.
func ExcludeFromCapture(uintptr, bool) bool { return true }

// The app serializes scan shortcuts and price fallback with macScan.
// Consume the permission before capture, even if the native call fails.
var manualFrame atomic.Bool

func BeginMacScan() func() {
	manualFrame.Store(true)
	return func() { manualFrame.Store(false) }
}

func captureFrame(f C.GameFrame, r image.Rectangle) (*image.RGBA, error) {
	if !manualFrame.Swap(false) {
		return nil, errors.New("screen capture requires a new shortcut press")
	}
	client := frameRect(f, int(f.scale))
	if f.window == 0 || r.Empty() || !r.In(client) {
		return nil, errors.New("capture outside active game window")
	}
	img := image.NewRGBA(image.Rectangle{Max: r.Size()})
	offset := r.Min.Sub(client.Min)
	if !bool(C.copyGamePixels(f, C.int(offset.X), C.int(offset.Y), C.int(r.Dx()), C.int(r.Dy()), unsafe.Pointer(&img.Pix[0]))) {
		return nil, errors.New("unable to capture the foreground PoE 2 window")
	}
	return img, nil
}
func CaptureGameClient() (*image.RGBA, image.Rectangle, error) {
	f := currentFrame()
	client := frameRect(f, int(f.scale))
	img, err := captureFrame(f, client)
	return img, client, err
}
func CaptureScreenRect(r image.Rectangle) (*image.RGBA, error) {
	return captureFrame(currentFrame(), r)
}

var visionLanguage atomic.Value

func SetOCRLanguage(tag string) {
	if tag == "" {
		tag = "en-US"
	}
	visionLanguage.Store(tag)
}
func ocrTag() string {
	if tag, ok := visionLanguage.Load().(string); ok {
		return tag
	}
	return "en-US"
}
func OCRLanguageInstalled(tag string) bool {
	if tag == "" {
		tag = "en-US"
	}
	name := C.CString(tag)
	defer C.free(unsafe.Pointer(name))
	return bool(C.supportedLanguage(name))
}
func recognizeLines(pixels []byte, w, h int) ([]OcrLine, error) {
	if w <= 0 || h <= 0 || w > len(pixels)/4/h {
		return nil, errors.New("invalid OCR dimensions")
	}
	name := C.CString(ocrTag())
	defer C.free(unsafe.Pointer(name))
	data := C.visionLines((*C.uchar)(&pixels[0]), C.int(w), C.int(h), name)
	if data == nil {
		return nil, errors.New("Vision text recognition failed")
	}
	defer C.free(unsafe.Pointer(data))
	var lines []OcrLine
	err := json.Unmarshal([]byte(C.GoString(data)), &lines)
	return lines, err
}
func ReadGameText() ([]OcrLine, int, int, error) {
	x, y, ok := CursorPosition()
	if !ok {
		return nil, 0, 0, errors.New("game cursor unavailable")
	}
	shot, r, err := CaptureGameClient()
	if err != nil {
		return nil, 0, 0, err
	}
	lines, err := recognizeRGBA(shot)
	return lines, x - r.Min.X, y - r.Min.Y, err
}
func ReadGamePanels(names []string, copied func(), first func(*image.RGBA, int) bool) (GamePanels, image.Rectangle, error) {
	f := currentFrame()
	client := frameRect(f, int(f.scale))
	w, h := client.Dx(), client.Dy()
	captured := int(float64(w) * runePanelWidths[len(runePanelWidths)-1])
	area := client
	area.Max.X = area.Min.X + captured
	shot, err := captureFrame(f, area)
	if copied != nil {
		copied()
	}
	if err != nil {
		return GamePanels{}, client, err
	}
	if first != nil && first(shot, h) {
		return GamePanels{Shot: shot}, client, nil
	}
	panels, err := readGamePanels(bgraPixels(shot), captured, w, h, names)
	if err == nil && !panels.IsWell && len(panels.Runes) == 0 {
		panels.Shot = shot
	}
	return panels, client, err
}
