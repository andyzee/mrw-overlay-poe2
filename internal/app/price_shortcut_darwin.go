package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>
#import <objc/runtime.h>

// Save the desktop presentation before borrowing this window for a game Space.
static char desktopPresentation;
static void gamePresentation(void *handle, bool game) {
	NSPanel *panel = (NSPanel *)handle;
	if (!panel) return;
	NSArray *previous = objc_getAssociatedObject(panel, &desktopPresentation);
	if (game) {
		if (!previous) objc_setAssociatedObject(panel, &desktopPresentation,
			@[@(panel.collectionBehavior), @(panel.level)], OBJC_ASSOCIATION_RETAIN_NONATOMIC);
		panel.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
		panel.level = NSFloatingWindowLevel;
	} else if (previous) {
		panel.collectionBehavior = [previous[0] unsignedIntegerValue];
		panel.level = [previous[1] integerValue];
		objc_setAssociatedObject(panel, &desktopPresentation, nil, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
	}
}
// Wails IsVisible reports occlusion, which can lag behind orderFront or
// briefly change during a Space transition. Check actual window ordering.
static bool pageOrdered(void *handle) {
    return [(NSWindow *)handle isVisible];
}
static void activateDesktop(void) {
	[NSApp activateIgnoringOtherApps:YES];
}

static long pasteboardChangeCount(void) {
	@autoreleasepool {
		return [NSPasteboard generalPasteboard].changeCount;
	}
}

static unsigned int pointerDisplay(void) {
	NSPoint point = [NSEvent mouseLocation];
	for (NSScreen *screen in [NSScreen screens]) {
		if (NSMouseInRect(point, screen.frame, NO))
			return [screen.deviceDescription[@"NSScreenNumber"] unsignedIntValue];
	}
	return 0;
}
*/
import "C"

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/i18n"
	"poe2filter/internal/overlay"
)

func macFrontGamePID() int      { return int(overlay.ForegroundWindow()) }
func speedrunGameRunning() bool { return overlay.MacGameRunning() }

func macPointerScreen(app *application.App) *application.Screen {
	if app == nil {
		return nil
	}
	id := application.InvokeSyncWithResult(func() uint32 { return uint32(C.pointerDisplay()) })
	return app.Screen.GetByID(fmt.Sprint(id))
}

// Keep existing settings in the shortcut recorder's format; Wails uses
// different names for these three keys when registering on macOS.
func macAccelerator(key string) string {
	parts := strings.Split(key, "+")
	last := len(parts) - 1
	switch strings.ToLower(parts[last]) {
	case "back":
		parts[last] = "Backspace"
	case "prior":
		parts[last] = "Page Up"
	case "next":
		parts[last] = "Page Down"
	}
	return strings.Join(parts, "+")
}

// Keep price and panel first so an existing Mac binding wins over a
// previously unused Windows default when loading older profiles.
const (
	macPrice = iota
	macPanel
	macMarket
	macCraft
	macTracker
	macHide
	macSplits
	macInventory
	macStash
	macExpedition
	macUndo
	macReset
	macChatStart
	macKeyCount = macChatStart + overlay.MaxChatCommands
)

type macShortcuts [macKeyCount]string

func macKeyList(cfg overlay.Settings) macShortcuts {
	var keys macShortcuts
	keys[macPanel] = cfg.PanelHotkey
	if cfg.Enabled {
		keys[macPrice], keys[macMarket], keys[macCraft] = cfg.Hotkey, cfg.MarketHotkey, cfg.CraftHotkey
		keys[macTracker], keys[macHide] = cfg.TrackerHotkey, cfg.HideHotkey
		if cfg.InventoryScan != overlay.ScanOff {
			keys[macInventory] = cfg.InventoryScanHotkey
		}
		if cfg.StashScan {
			keys[macStash] = cfg.StashScanHotkey
		}
		keys[macExpedition] = cfg.ExpeditionHotkey
		keys[macUndo], keys[macReset] = cfg.ExpeditionUndoHotkey, cfg.ExpeditionResetHotkey
		if cfg.SpeedrunBox {
			keys[macSplits] = cfg.SpeedrunHotkey
		}
	}
	if cfg.ChatEnabled {
		for i, c := range cfg.ChatCommands() {
			if i >= overlay.MaxChatCommands {
				break
			}
			keys[macChatStart+i] = c.Hotkey
		}
	}
	return keys
}

func macBindings(cfg overlay.Settings) (macShortcuts, error) {
	keys := macKeyList(cfg)
	var conflict error
	for i, key := range keys {
		if key == "" {
			continue
		}
		keys[i] = macAccelerator(key)
		for _, previous := range keys[:i] {
			if strings.EqualFold(previous, keys[i]) {
				keys[i] = ""
				conflict = overlay.ErrSameHotkey
				break
			}
		}
	}
	return keys, conflict
}

func validateMacBindings(old, next overlay.Settings) error {
	// Permit unrelated edits on profiles that already had a collision.
	if macKeyList(old) == macKeyList(next) {
		return nil
	}
	_, err := macBindings(next)
	return err
}

func (s *AppService) macShortcutKeys(gameActive bool) macShortcuts {
	s.overlayMu.RLock()
	defer s.overlayMu.RUnlock()
	if !gameActive || s.hotkeyCapture {
		return macShortcuts{}
	}
	keys, _ := macBindings(s.overlaySettings)
	if s.meta.TestMode {
		clear(keys[macInventory:macChatStart])
	}
	if view := s.macPage.Load(); view != nil {
		keys[macPrice], keys[macHide], keys[macSplits] = "", "", ""
		clear(keys[macInventory:])
		if view.page == s.settingsWindow {
			return macShortcuts{macPanel: keys[macPanel]}
		}
	}
	return keys
}

// withInteractivePage keeps desktop launches in the desktop flow. In the game
// only the last requested page may appear, even if an older WebView loads last.
func (s *AppService) withInteractivePage(pg *page, show func()) {
	if s.app == nil {
		s.pages.with(pg, show)
		return
	}
	application.InvokeSync(func() {
		s.dismissMacPage()
		if macFrontGamePID() == 0 {
			s.pages.with(pg, func() {
				application.InvokeSync(func() {
					if s.macPage.Load() == nil {
						C.activateDesktop()
						show()
					}
				})
			})
			return
		}
		next := &macPageRequest{page: pg, screen: macPointerScreen(s.app)}
		s.macPage.Store(next)
		s.HideOverlay()
		s.pages.with(pg, func() {
			application.InvokeSync(func() {
				if s.macPage.Load() != next || macFrontGamePID() == 0 {
					return
				}
				C.gamePresentation(pg.NativeWindow(), true)
				if next.screen != nil {
					pg.SetScreen(next.screen)
				}
				show()
				next.shown = true
			})
		})
	})
}

// Called on the main thread. Clear the request before hiding, including
// when the page is still loading and has no window to hide yet.
func (s *AppService) dismissMacPage() {
	if current := s.macPage.Swap(nil); current != nil && current.shown {
		if current.page == s.trackerWindow {
			s.cancelMacPlacement()
		}
		current.page.Hide()
		if current.page == s.settingsWindow {
			_ = s.SetHotkeyCapture(false)
		}
		C.gamePresentation(current.page.NativeWindow(), false)
	}
}

type macPress struct {
	action int
	key    string
}

func (s *AppService) currentMacPress(p macPress) bool {
	return p.key != "" && s.macShortcutKeys(macFrontGamePID() != 0)[p.action] == p.key
}

func (s *AppService) showMacCard(p macPress, snap overlay.Snapshot) {
	if p.action == macHide {
		snap.Mode = "hide"
	}
	s.setOverlaySnapshot(snap)
	s.pages.with(s.overlayWindow, func() {
		application.InvokeSync(func() {
			if s.currentMacPress(p) {
				s.openOverlay(false)
			}
		})
	})
}

// Release all changed bindings before registering replacements, including
// when two shortcuts have swapped places.
func (s *AppService) bindMacKeys(prev, next macShortcuts, bound *macShortcuts, press chan<- macPress) {
	for i, key := range bound {
		if key != "" && key != next[i] {
			_ = s.app.GlobalShortcut.Unregister(key)
			bound[i] = ""
		}
	}
	for i, key := range next {
		if key == "" || key == prev[i] {
			continue
		}
		p := macPress{i, key}
		err := s.app.GlobalShortcut.Register(key, func() {
			select {
			case press <- p:
			default:
			}
		})
		if err != nil {
			log.Printf("macOS shortcut %s: %v", key, err)
			if i == macPrice {
				s.showMacCard(p, overlay.Snapshot{Error: err.Error()})
			}
			continue
		}
		bound[i] = key
	}
}

func (s *AppService) macToolShortcut(p macPress) {
	application.InvokeSync(func() {
		if !s.currentMacPress(p) {
			return
		}
		view := s.macPage.Load()
		switch p.action {
		case macPanel:
			if view != nil {
				s.dismissMacPage()
			} else {
				s.showPanel()
			}
		case macMarket:
			if view != nil && view.page == s.marketWindow {
				s.dismissMacPage()
			} else {
				s.ShowMarket()
			}
		case macTracker:
			if view != nil && view.page == s.trackerWindow {
				s.dismissMacPage()
			} else {
				s.ShowTracker()
			}
		case macCraft:
			if view != nil && view.page == s.craftWindow {
				s.dismissMacPage()
			} else {
				s.ShowCraft()
			}
		case macSplits:
			go s.ToggleSpeedrunExpanded()
		}
	})
}

// A capture belongs to the shortcut that started it. A new action, a
// changed binding or leaving the game invalidates the outstanding result.
func (s *AppService) watchMacGameShortcuts(ctx context.Context) {
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	press := make(chan macPress, 1)
	var wanted, bound macShortcuts
	var pending <-chan overlay.Snapshot
	var reading macPress
	var cancelRead context.CancelFunc
	var lastCopy C.long
	var askedPermission bool
	stopRead := func() {
		if cancelRead != nil {
			cancelRead()
		}
		cancelRead, pending = nil, nil
	}
	defer stopRead()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			if s.macPage.Load() != nil {
				application.InvokeSync(func() {
					if view := s.macPage.Load(); view != nil && (macFrontGamePID() == 0 || view.shown && !bool(C.pageOrdered(view.page.NativeWindow()))) {
						s.dismissMacPage()
					}
				})
			}
			active := macFrontGamePID() != 0
			keys := s.macShortcutKeys(active)
			if keys[macExpedition] == "" && keys[macInventory] == "" && keys[macStash] == "" {
				s.dismissMacScans()
			}
			if keys == wanted {
				continue
			}
			stopRead()
			if (wanted[macPrice] != "" && wanted[macPrice] != keys[macPrice]) || (wanted[macHide] != "" && wanted[macHide] != keys[macHide]) {
				s.HideOverlay()
			}
			lastCopy = C.pasteboardChangeCount()
			s.bindMacKeys(wanted, keys, &bound, press)
			wanted = keys
		case p := <-press:
			if bound[p.action] != p.key || !s.currentMacPress(p) {
				continue
			}
			if p.action >= macInventory && p.action < macChatStart {
				if pending == nil {
					go s.macScanShortcut(p)
				}
				continue
			}
			if p.action >= macChatStart {
				if pending == nil {
					if line := s.macChatLine(p); line != "" {
						go s.sendChatCommand(line)
					}
				}
				continue
			}
			if p.action != macPrice && p.action != macHide && (p.action != macCraft || s.macPage.Load() != nil) {
				stopRead()
				s.macToolShortcut(p)
				continue
			}
			before := C.pasteboardChangeCount()
			automatic := macInputReady()
			if !automatic && before == lastCopy {
				if pending != nil {
					continue
				}
				if p.action == macCraft {
					s.macToolShortcut(p)
					continue
				}
				if s.overlayWindow.IsVisible() {
					s.HideOverlay()
					continue
				}
				s.showMacCard(p, overlay.Snapshot{Error: i18n.T("overlay.macCopyAccess")})
				if !askedPermission {
					askedPermission = true
					go func() { C.CGRequestPostEventAccess() }()
				}
				continue
			}
			stopRead()
			reading = p
			lastCopy = before
			readCtx, cancel := context.WithCancel(ctx)
			cancelRead = cancel
			result := make(chan overlay.Snapshot, 1)
			pending = result
			go func() {
				// Serialize item reads with manual scans and chat commands.
				s.macScan.Lock()
				s.macInput.Lock()
				if readCtx.Err() != nil {
					s.macInput.Unlock()
					s.macScan.Unlock()
					return
				}
				// Only accept clipboard changes after acquiring the input lock.
				baseline := C.pasteboardChangeCount()
				var raw string
				var allowScreen bool
				if automatic && postGameCopy() {
					raw, allowScreen = awaitMacItemCopy(readCtx, func() bool { return macFrontGamePID() != 0 && C.pasteboardChangeCount() != baseline }, s.app.Clipboard.Text)
				} else if !automatic && before == baseline && macFrontGamePID() != 0 {
					raw, _ = s.app.Clipboard.Text()
				}
				s.macInput.Unlock()
				s.macScan.Unlock()
				if readCtx.Err() == nil {
					result <- s.macPriceSnapshot(readCtx, raw, allowScreen)
				}
			}()
		case snap := <-pending:
			stopRead()
			if !s.currentMacPress(reading) || s.macPage.Load() != nil {
				continue
			}
			if reading.action == macCraft {
				item := snap.Item
				if item != nil && craftClasses[item.Class] {
					s.rememberItem(item)
				} else {
					item = nil
				}
				application.InvokeSync(func() {
					if s.currentMacPress(reading) && s.macPage.Load() == nil {
						s.showCraftWindow(item)
					}
				})
				continue
			}
			if s.overlayWindow.IsVisible() && snap.Item != nil {
				previous := s.GetOverlaySnapshot()
				if previous.Item != nil && previous.Item.Raw == snap.Item.Raw && (previous.Mode == "hide") == (reading.action == macHide) {
					s.HideOverlay()
					continue
				}
			}
			s.showMacCard(reading, snap)
		}
	}
}

// Poll only the pasteboard generation, never its contents. A single screen
// capture is an alternative only if no clipboard read was attempted.
func awaitMacItemCopy(ctx context.Context, changed func() bool, readText func() (string, bool)) (raw string, allowScreen bool) {
	timeout := time.NewTimer(900 * time.Millisecond)
	defer timeout.Stop()
	tick := time.NewTicker(15 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return "", false
		case <-timeout.C:
			return "", ctx.Err() == nil
		case <-tick.C:
			if !changed() {
				continue
			}
			// Give the new pasteboard owner time to publish the item.
			select {
			case <-ctx.Done():
				return "", false
			case <-time.After(30 * time.Millisecond):
			}
			if ctx.Err() != nil || !changed() {
				return "", false
			}
			raw, ok := readText()
			if !ok || ctx.Err() != nil {
				return "", false
			}
			return raw, false
		}
	}
}

func (s *AppService) macPriceSnapshot(ctx context.Context, raw string, allowScreen bool) overlay.Snapshot {
	empty := strings.TrimSpace(raw) == ""
	if empty && (!allowScreen || s.meta.TestMode || s.app == nil || !macScreenReady() || macFrontGamePID() == 0) {
		return overlay.Snapshot{Error: i18n.T("overlay.noCopy")}
	}
	catalog, err := s.overlayCatalog.Load(ctx)
	if err != nil {
		return overlay.Snapshot{Error: i18n.T("overlay.catalogFailed", err)}
	}
	var shown string
	if empty {
		if ctx.Err() != nil || s.macPage.Load() != nil || !s.macScan.TryLock() {
			return overlay.Snapshot{Error: i18n.T("overlay.noCopy")}
		}
		defer s.macScan.Unlock()
		defer overlay.BeginMacScan()()
		var ok bool
		raw, shown, ok = s.itemFromScreen(catalog)
		if !ok {
			return overlay.Snapshot{Error: i18n.T("overlay.noCopy")}
		}
	}
	item, err := overlay.ParseItemWith(raw, catalog, overlay.ParseOptions{SignedIn: s.overlayClient.SignedIn()})
	if err != nil {
		return overlay.Snapshot{Error: i18n.T("overlay.notAnItem")}
	}
	setScreenName(&item, shown)
	return overlay.Snapshot{Item: &item}
}
