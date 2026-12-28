package overlay

import (
	"image"
	"testing"
)

func TestMacSingleFrame(t *testing.T) {
	finish := BeginMacScan()
	defer finish()
	// An invalid region fails before contacting ScreenCaptureKit.
	if _, err := CaptureScreenRect(image.Rectangle{}); err == nil || manualFrame.Load() {
		t.Fatal("a failed capture must consume the shortcut")
	}
	if _, _, err := CaptureGameClient(); err == nil || err.Error() != "screen capture requires a new shortcut press" {
		t.Fatalf("second capture was not blocked: %v", err)
	}
	finish()
	cancel := BeginMacScan()
	cancel()
	if manualFrame.Load() {
		t.Fatal("unused capture permission leaked")
	}
}
