package app

import (
	"log"
	"time"

	"poe2filter/internal/overlay"
	"poe2filter/internal/pad"
)

// The controller. In the game two buttons together (Settings.Controller) are
// the price check's shortcut, and held the price labels' (Alt+Q). A price
// window opened so takes the focus, since the game goes by the controller
// only while it has it, and is used with the controller until it closes.

const (
	padPace    = 8 * time.Millisecond   // between reads in the game and the price window
	padIdle    = 100 * time.Millisecond // while neither is in front
	padMissing = time.Second            // without a controller, or switched off
)

// padCombination is the shortcut's buttons, 0 while it is off.
func (s *AppService) padCombination() pad.Buttons {
	s.overlayMu.RLock()
	defer s.overlayMu.RUnlock()
	if !s.overlaySettings.Enabled {
		return 0
	}
	return pad.Parse(s.overlaySettings.Controller)
}

// padWindowUp tells whether the price window is up for the controller.
func (s *AppService) padWindowUp() bool {
	if !s.padWindow.Load() {
		return false
	}
	hwnd := uintptr(s.overlayWindow.NativeWindow())
	return overlay.WindowVisible(hwnd) && overlay.ForegroundWindow() == hwnd
}

// watchPad follows the controller for as long as the app runs.
func (s *AppService) watchPad() {
	var (
		reader  pad.Reader
		keys    pad.Keys
		chord   pad.Chord
		closing bool // B is down in the price window
	)
	for pace := padPace; ; time.Sleep(pace) {
		now := time.Now()
		combination := s.padCombination()
		down, connected := pad.Buttons(0), false
		if combination != 0 {
			down, connected = reader.Read(now)
		}
		s.padDown.Store(uint32(down))
		if !connected {
			pace, chord, closing = padMissing, pad.Chord{}, false
			keys.Hold(0)
			continue
		}
		if s.padWindowUp() {
			pace, chord = padPace, pad.Chord{}
			for _, press := range keys.See(now, down) {
				if press.Button == "b" {
					closing = true
					continue
				}
				s.overlayWindow.tell("pad", press)
			}
			// Closed as B comes up again: still down, the game would take
			// it for a press of its own.
			if closing && down&pad.B == 0 {
				closing = false
				s.closePadWindow()
			}
			continue
		}
		closing = false
		keys.Hold(down)
		if !overlay.IsGameWindow(overlay.ForegroundWindow()) {
			pace, chord = padIdle, pad.Chord{}
			continue
		}
		pace = padPace
		switch chord.See(now, down, combination) {
		case pad.Tap:
			go s.captureItem("", true)
		case pad.Hold:
			go s.captureExpedition()
		}
	}
}

// closePadWindow closes the price window and sees that the game has the
// focus again.
func (s *AppService) closePadWindow() {
	s.HideOverlay()
	for range 10 {
		if front := overlay.ForegroundWindow(); front != 0 {
			if overlay.IsGameWindow(front) {
				return
			}
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	overlay.FocusGame()
}

// takePadFocus puts the price window in front for the controller; ok is
// false when Windows does not let it.
func (s *AppService) takePadFocus() bool {
	if !overlay.BringToFront(uintptr(s.overlayWindow.NativeWindow())) {
		log.Print("pad: the price window could not be put in front")
		return false
	}
	s.overlayWindow.Focus()
	return true
}

// padPressed tells whether one of the buttons is down now.
func (s *AppService) padPressed(buttons pad.Buttons) bool {
	return pad.Buttons(s.padDown.Load())&buttons != 0
}
