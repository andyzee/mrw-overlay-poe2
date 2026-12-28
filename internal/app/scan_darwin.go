package app

import (
	"image"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/overlay"
)

func macScreenReady() bool { return overlay.MacScreenReady() }

func (s *AppService) macScanShortcut(p macPress) {
	if !s.currentMacPress(p) || s.meta.TestMode || s.macPage.Load() != nil {
		return
	}
	switch p.action {
	case macUndo:
		if !s.clearRitual() {
			s.UndoExpeditionChoice()
		}
		return
	case macReset:
		s.ResetExpeditionMap()
		return
	}
	if !s.macScan.TryLock() {
		return
	}
	defer s.macScan.Unlock()
	// Request screen recording only on a deliberate scan shortcut. A
	// permission dialog may have moved focus, so re-check the binding.
	if !macScreenReady() {
		application.InvokeSync(func() { overlay.RequestMacScreen() })
		if !macScreenReady() {
			if client, ok := overlay.GameClient(); ok && s.currentMacPress(p) {
				s.showInvScan(InvScanView{
					Message: "screenAccess",
					Right:   0.7 * float64(client.Dx()),
					Top:     0.1 * float64(client.Dy()),
					Scale:   float64(client.Dy()) / 2160,
				}, client)
			}
			return
		}
	}
	if !s.currentMacPress(p) || s.macPage.Load() != nil {
		return
	}
	s.HideOverlay()
	defer overlay.BeginMacScan()()
	switch p.action {
	case macInventory:
		s.captureInventory()
	case macStash:
		s.captureStash()
	case macExpedition:
		s.captureExpedition()
	}
}

// Full-size transparent panels use the same point-space placement as HUDs.
// The Svelte views divide the scan coordinates by the screen pixel ratio.
func (s *AppService) showScan(pg *page, client image.Rectangle) {
	application.InvokeSync(func() {
		pid := macFrontGamePID()
		if pid == 0 || s.macPage.Load() != nil || !s.GetOverlaySettings().Enabled {
			return
		}
		current, ok := overlay.GameClient()
		if !ok || current != client {
			return
		}
		if r := macGameBounds(pid); !r.Empty() {
			placeMacHUD(pg, r)
		}
	})
}

func (s *AppService) dismissMacScans() {
	if s.expeditionShowing() {
		s.hideExpedition()
	}
	if pg := s.invScanWindow; pg != nil && pg.IsVisible() {
		pg.Hide()
	}
}
