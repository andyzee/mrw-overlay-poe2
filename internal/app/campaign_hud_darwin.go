package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>

// WindowServer supplies desktop coordinates in logical points, with the
// primary display's upper-left corner as the origin. No image is requested.
static void placeHUD(void *handle, int x, int y, int width, int height) {
    NSWindow *w = (NSWindow *)handle;
    NSScreen *primary = [[NSScreen screens] firstObject];
    if (!primary || !w) return;
    NSRect frame = NSMakeRect(x, NSMaxY(primary.frame) - y - height, width, height);
    if (!NSEqualRects(w.frame, frame)) [w setFrame:frame display:YES];
    if (!w.isVisible || !w.ignoresMouseEvents) [w orderFrontRegardless];
}

static CGRect hudFrame(void *handle) {
    NSWindow *w = (NSWindow *)handle;
    NSScreen *primary = [[NSScreen screens] firstObject];
    if (!primary || !w.isVisible) return CGRectZero;
    NSRect frame = w.frame;
    frame.origin.y = NSMaxY(primary.frame) - NSMaxY(frame);
    return frame;
}
*/
import "C"

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/campaign"
	"poe2filter/internal/expeditionhistory"
	"poe2filter/internal/filter"
	"poe2filter/internal/overlay"
)

func (s *AppService) startMacGameTools(ctx context.Context) {
	support, _ := os.UserConfigDir()
	if path := macGameLogPath(s.meta.DataDir, support); path != "" {
		s.gameLog.Store(path)
		s.whispers.Follow(path)
		s.placeCampaign()
	}
	if !s.meta.TestMode {
		s.loadInvScanIcons()
		go s.autoScanLoop(ctx)
	}
	go s.watchMacGameShortcuts(ctx)
	go s.watchMacCampaignHUD(ctx)
}

// Keep a manually chosen log even if its volume is temporarily offline.
// Custom Steam libraries can also be found via the saved game filter folder.
func macGameLogPath(dataDir, support string) string {
	if path, err := os.ReadFile(filepath.Join(dataDir, "game-log-path")); err == nil && filepath.IsAbs(string(path)) {
		return string(path)
	}
	var installs []string
	if dir := filter.SelectedDirectory(dataDir); filepath.Base(dir) == "ItemFilters" && filepath.Base(filepath.Dir(dir)) == "Preferences" {
		installs = append(installs, filepath.Dir(filepath.Dir(dir)))
	}
	if support != "" {
		installs = append(installs, filepath.Join(support, "Steam", "steamapps", "common", "Path of Exile 2"))
	}
	for _, root := range installs {
		log := filepath.Join(root, "Cache", "Logs", "Client.txt")
		if st, err := os.Stat(log); err == nil && st.Mode().IsRegular() {
			return log
		}
	}
	return ""
}

func macRect(r C.CGRect) image.Rectangle {
	x, y := int(r.origin.x), int(r.origin.y)
	return image.Rect(x, y, x+int(r.size.width), y+int(r.size.height))
}

func macGameBounds(pid int) image.Rectangle {
	if pid == 0 {
		return image.Rectangle{}
	}
	return overlay.MacWindowBounds(pid)
}

// Geometry, CSS sizes and AppKit frames are all in points even on Retina.
func (s *AppService) macHUDRect(box string, client image.Rectangle, cfg overlay.Settings) image.Rectangle {
	var r image.Rectangle
	switch box {
	case "campaign":
		r = boxRect(client, cfg.CampaignCorner, cfg.CampaignX, cfg.CampaignY, 1, campaignBoxWidth, s.boxHeight(box))
	case "speedrun":
		r = boxRect(client, cfg.SpeedrunCorner, cfg.SpeedrunX, cfg.SpeedrunY, 1, speedrunBoxWidth, s.boxHeight(box))
	case "loot":
		r = boxRect(client, cfg.LootCorner, cfg.LootX, cfg.LootY, 1, lootBoxWidth, lootBoxFrame+lootBoxLines(cfg.LootBoxFields)*lootBoxLine)
	case "expedition":
		names := 0
		if cfg.ExpeditionStripNames && !s.expeditionPlacing.Load() {
			names = expeditionhistory.Open(s.expeditionLog.Entries(s.overlayClient.League())).Maps
		}
		w, h := expeditionStripSize(names)
		r = boxRect(client, cfg.ExpeditionCorner, cfg.ExpeditionX, cfg.ExpeditionY, 1, w, h)
	case "earnings":
		r = earningsRect(client, cfg.EarningsCorner, cfg.EarningsX, cfg.EarningsY, 1)
	}
	return r.Intersect(client)
}

var macBoxes = [...]string{"campaign", "speedrun", "earnings", "loot", "expedition"}

// A fresh foreground check at presentation time also handles a game switch
// while a lazy WebView is being created. Loading never opens a box by itself.
func (s *AppService) watchMacCampaignHUD(ctx context.Context) {
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	var up [len(macBoxes)]bool
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		cfg := s.GetOverlaySettings()
		var pid int
		var known, timed, sales, loot, expedition bool
		if s.macPage.Load() == nil {
			if cfg.Enabled && cfg.CampaignBox {
				if id, _ := s.campaignArea.Load().(string); id != "" {
					_, _, known = campaign.Find(id)
				}
			}
			timed = cfg.Enabled && cfg.SpeedrunBox && s.speedrunShowing()
			sales = cfg.TradeHistory && cfg.EarningsOverlay
			loot = s.lootBoxOn()
			expedition = s.expeditionStripOn() && len(s.expeditionLog.Entries(s.overlayClient.League())) > 0
			if known || timed || sales || loot || expedition {
				pid = macFrontGamePID()
			}
		}
		client := macGameBounds(pid)
		if client.Empty() && up == [len(macBoxes)]bool{} {
			continue
		}
		application.InvokeSync(func() {
			active := !client.Empty() && macFrontGamePID() == pid && s.macPage.Load() == nil
			for i, show := range [...]bool{known, timed, sales, loot, expedition} {
				box := macBoxes[i]
				pg, placing := s.boxWindow(box)
				dragging := false
				if up[i] {
					dragging = s.readMacGrip(pg, box)
				}
				if placing || !active || !show {
					if up[i] {
						overlay.HideMacGrip(pg.NativeWindow())
						if !placing {
							pg.Hide()
						}
						up[i] = false
					}
					continue
				}
				if !dragging && s.pages.open(pg, nil) {
					r := s.macHUDRect(box, client, s.GetOverlaySettings())
					placeMacHUD(pg, r)
					overlay.ShowMacGrip(pg.NativeWindow(), macGripRect(client, r), client)
					up[i] = true
				}
			}
		})
	}
}

// Keep the Windows corner preference, with extra hit padding in points.
func macGripRect(client, r image.Rectangle) image.Rectangle {
	return clampMacHUD(sizedGripRect(client, r, 24, 18, gripGap), client)
}

// A drag owns the frame until mouse-up. Save it before the next layout
// (or before hiding the widget) so a refresh cannot undo a finished drag.
func (s *AppService) readMacGrip(pg *page, box string) bool {
	dragging, client := overlay.ReadMacGrip(pg.NativeWindow())
	if !client.Empty() {
		if r := macRect(C.hudFrame(pg.NativeWindow())); !r.Empty() {
			s.saveBoxPosition(box, clampMacHUD(r, client), client)
			s.trackerWindow.tell("hud-position", box)
		}
	}
	return dragging
}

func placeMacHUD(pg *page, r image.Rectangle) {
	C.placeHUD(pg.NativeWindow(), C.int(r.Min.X), C.int(r.Min.Y), C.int(r.Dx()), C.int(r.Dy()))
}

func (s *AppService) macPlacement(box string) (*atomic.Bool, func()) {
	switch box {
	case "loot":
		return &s.lootPlacing, s.emitLootStatus
	case "expedition":
		return &s.expeditionPlacing, s.expeditionChanged
	case "campaign":
		return &s.campaignPlacing, s.campaignChanged
	case "speedrun":
		return &s.speedrunPlacing, s.speedrunChanged
	default:
		return &s.earningsPlacing, func() { s.emitTradeHistory(s.GetTradeHistory()) }
	}
}

// Only the tracker in the game's Space can lend mouse input to a HUD.
func (s *AppService) beginMacPlacement(box string) string {
	return application.InvokeSyncWithResult(func() string {
		view := s.macPage.Load()
		pg, _ := s.boxWindow(box)
		client := macGameBounds(macFrontGamePID())
		if view == nil || view.page != s.trackerWindow || !view.shown || pg == nil || client.Empty() {
			return PlaceNoGame
		}
		s.cancelMacPlacement()
		placing, changed := s.macPlacement(box)
		placing.Store(true)
		changed()
		s.pages.with(pg, func() {
			application.InvokeSync(func() {
				if !placing.Load() || s.macPage.Load() != view || macFrontGamePID() == 0 {
					return
				}
				s.readMacGrip(pg, box)
				overlay.HideMacGrip(pg.NativeWindow())
				pg.SetIgnoreMouseEvents(false)
				placeMacHUD(pg, s.macHUDRect(box, client, s.GetOverlaySettings()))
			})
		})
		return PlaceOK
	})
}

func (s *AppService) cancelMacPlacement() {
	for _, box := range macBoxes {
		if _, placing := s.boxWindow(box); placing {
			s.finishMacPlacement(box, false)
		}
	}
}

func (s *AppService) finishMacPlacement(box string, save bool) {
	application.InvokeSync(func() {
		placing, changed := s.macPlacement(box)
		if !placing.Swap(false) {
			return
		}
		pg, _ := s.boxWindow(box)
		if s.pages.isReady(pg) {
			r := macRect(C.hudFrame(pg.NativeWindow()))
			pg.SetIgnoreMouseEvents(true)
			pg.Hide()
			if save && !r.Empty() {
				if client := macGameBounds(macFrontGamePID()); !client.Empty() {
					s.saveBoxPosition(box, clampMacHUD(r, client), client)
					s.trackerWindow.tell("hud-position", box)
				}
			}
		}
		changed()
	})
}

// A native drag may leave the game, including onto a different display.
func clampMacHUD(r, client image.Rectangle) image.Rectangle {
	x := max(client.Min.X, min(r.Min.X, client.Max.X-r.Dx()))
	y := max(client.Min.Y, min(r.Min.Y, client.Max.Y-r.Dy()))
	return r.Add(image.Pt(x, y).Sub(r.Min))
}
