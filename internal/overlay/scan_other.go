//go:build !windows && !darwin

package overlay

import (
	"errors"
	"image"
)

func EscapeDown() bool                 { return false }
func CursorPosition() (int, int, bool) { return 0, 0, false }
func CaptureGameClient() (*image.RGBA, image.Rectangle, error) {
	return nil, image.Rectangle{}, errors.New("screen reading is unsupported on this platform")
}
func CaptureScreenRect(image.Rectangle) (*image.RGBA, error) {
	return nil, errors.New("screen reading is unsupported on this platform")
}
func MoveCursor(int, int) bool              { return false }
func MouseButtonDown() bool                 { return false }
func ExcludeFromCapture(uintptr, bool) bool { return false }
func ReadGameText() ([]OcrLine, int, int, error) {
	return nil, 0, 0, errors.New("screen text reading is unsupported on this platform")
}
func recognizeRGBA(*image.RGBA) ([]OcrLine, error) {
	return nil, errors.New("screen text reading is unsupported on this platform")
}
func ReadGamePanels([]string, func(), func(*image.RGBA, int) bool) (GamePanels, image.Rectangle, error) {
	return GamePanels{}, image.Rectangle{}, errors.New("screen text reading is unsupported on this platform")
}
func ClickOrEscape() bool { return false }

// SetOCRLanguage has no recognizer to set on this platform.
func SetOCRLanguage(string) {}

// OCRLanguageInstalled is false: there is no recognizer on this platform.
func OCRLanguageInstalled(string) bool { return false }

func LeftButtonDown() bool                { return false }
func ForegroundWindow() uintptr           { return 0 }
func IsGameWindow(uintptr) bool           { return false }
func GameClient() (image.Rectangle, bool) { return image.Rectangle{}, false }
