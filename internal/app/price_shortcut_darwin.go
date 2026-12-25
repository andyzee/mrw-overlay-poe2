package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>
#import <objc/runtime.h>

static NSString *const gameBundleID = @"com.GGG.PathOfExile2";

static bool gameRunning(void) {
    @autoreleasepool {
        return [NSRunningApplication runningApplicationsWithBundleIdentifier:gameBundleID].count > 0;
    }
}

static pid_t frontGamePID(void) {
	@autoreleasepool {
		NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
		return [app.bundleIdentifier isEqualToString:gameBundleID] ? app.processIdentifier : 0;
	}
}

// Target this instance of the game throughout the chord. Set the flags
// explicitly so Option from the physical hotkey is not part of Control+C.
static bool postGameCopy(void) {
	pid_t pid = frontGamePID();
	if (!pid) return false;
	const CGKeyCode keys[] = {kVK_Control, kVK_ANSI_C, kVK_ANSI_C, kVK_Control};
	CGEventRef events[4] = {NULL};
	bool ready = true;
	for (int i = 0; i < 4; i++) {
		events[i] = CGEventCreateKeyboardEvent(NULL, keys[i], i < 2);
		if (!events[i]) { ready = false; break; }
		CGEventSetFlags(events[i], i < 3 ? kCGEventFlagMaskControl : 0);
	}
	ready = ready && frontGamePID() == pid;
	for (int i = 0; i < 4 && events[i]; i++) {
		if (ready) CGEventPostToPid(pid, events[i]);
		CFRelease(events[i]);
	}
	return ready;
}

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

func macFrontGamePID() int      { return int(C.frontGamePID()) }
func speedrunGameRunning() bool { return bool(C.gameRunning()) }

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

type macShortcuts struct {
	price string
	panel string
}

func (s *AppService) macShortcutKeys(gameActive bool) macShortcuts {
	s.overlayMu.RLock()
	defer s.overlayMu.RUnlock()
	if !gameActive || s.hotkeyCapture {
		return macShortcuts{}
	}
	settings := s.overlaySettings
	keys := macShortcuts{panel: macAccelerator(settings.PanelHotkey)}
	if settings.Enabled {
		// Older profiles were allowed to use the panel key for price checking.
		if strings.EqualFold(settings.Hotkey, settings.PanelHotkey) {
			keys.panel = ""
		}
		if s.macPage.Load() == nil {
			keys.price = macAccelerator(settings.Hotkey)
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
		if C.frontGamePID() == 0 {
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
				if s.macPage.Load() != next || C.frontGamePID() == 0 {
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
		current.page.Hide()
		if current.page == s.settingsWindow {
			_ = s.SetHotkeyCapture(false)
		}
		C.gamePresentation(current.page.NativeWindow(), false)
	}
}

func (s *AppService) showMacPriceSnapshot(snap overlay.Snapshot) {
	s.setOverlaySnapshot(snap)
	s.pages.with(s.overlayWindow, func() {
		application.InvokeSync(func() {
			if s.macShortcutKeys(C.frontGamePID() != 0).price != "" {
				s.openOverlay(false)
			}
		})
	})
}

// Only the registered shortcut reads the pasteboard. Switching apps releases
// the key and invalidates any catalog lookup still in flight.
func (s *AppService) watchMacGameShortcuts(ctx context.Context) {
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	press := make(chan string, 1)
	var pending <-chan overlay.Snapshot
	var lastCopy C.long
	var wanted, panelKey string
	var panelBound bool
	panelPress := make(chan string, 1)
	var bound, opened, askedPermission bool
	var cancelRead context.CancelFunc
	defer func() {
		if cancelRead != nil {
			cancelRead()
		}
	}()
	for {
		select {
		case <-ctx.Done():
			return // Wails releases its shortcuts on shutdown.
		case key := <-panelPress:
			if !panelBound || key != panelKey || key != s.macShortcutKeys(C.frontGamePID() != 0).panel {
				continue
			}
			application.InvokeSync(func() {
				if s.macPage.Load() != nil {
					s.dismissMacPage()
				} else {
					s.showPanel()
				}
			})
		case <-tick.C:
			if s.macPage.Load() != nil {
				application.InvokeSync(func() {
					if view := s.macPage.Load(); view != nil && (C.frontGamePID() == 0 || view.shown && !bool(C.pageOrdered(view.page.NativeWindow()))) {
						s.dismissMacPage()
					}
				})
			}
			keys := s.macShortcutKeys(C.frontGamePID() != 0)
			panel := keys.panel
			if panel != panelKey && panelBound {
				_ = s.app.GlobalShortcut.Unregister(panelKey)
				panelBound = false
			}
			// Release the old price registration before binding a reassigned panel key.
			key := keys.price
			if key != wanted && bound {
				_ = s.app.GlobalShortcut.Unregister(wanted)
				bound = false
			}
			if panel != panelKey {
				panelKey = panel
				if panel != "" {
					err := s.app.GlobalShortcut.Register(panel, func() {
						select {
						case panelPress <- panel:
						default:
						}
					})
					panelBound = err == nil
					if err != nil {
						log.Printf("panel shortcut %s: %v", panel, err)
					}
				}
			}
			if key == wanted {
				continue
			}
			if cancelRead != nil {
				cancelRead()
				cancelRead = nil
			}
			if opened {
				s.HideOverlay()
			}
			wanted, bound, opened, pending = key, false, false, nil
			if key == "" {
				continue
			}
			lastCopy = C.pasteboardChangeCount()
			err := s.app.GlobalShortcut.Register(key, func() {
				select {
				case press <- key:
				default:
				}
			})
			if err != nil {
				s.showMacPriceSnapshot(overlay.Snapshot{Error: err.Error()})
				opened = true
			} else {
				bound = true
			}
		case key := <-press:
			if key != wanted || !bound || key != s.macShortcutKeys(C.frontGamePID() != 0).price {
				continue
			}
			before := C.pasteboardChangeCount()
			automatic := bool(C.CGPreflightPostEventAccess())
			if !automatic && before == lastCopy {
				if pending != nil {
					continue // No new manual copy to replace the current one.
				}
				if opened && s.overlayWindow.IsVisible() {
					s.HideOverlay()
					opened = false
					continue
				}
				s.showMacPriceSnapshot(overlay.Snapshot{Error: i18n.T("overlay.macCopyAccess")})
				opened = true
				if !askedPermission {
					askedPermission = true
					go func() { C.CGRequestPostEventAccess() }()
				}
				continue
			}

			if cancelRead != nil {
				cancelRead()
			}
			lastCopy = before
			readCtx, cancel := context.WithCancel(ctx)
			cancelRead = cancel
			result := make(chan overlay.Snapshot, 1)
			pending = result
			posted := automatic && bool(C.postGameCopy())
			go func() {
				var raw string
				if automatic {
					if posted {
						raw = awaitMacItemCopy(readCtx, func() bool {
							return C.frontGamePID() != 0 && C.pasteboardChangeCount() != before
						}, s.app.Clipboard.Text)
					}
				} else if C.frontGamePID() != 0 {
					// A new manual copy made while the game was active.
					raw, _ = s.app.Clipboard.Text()
				}
				// The catalog fetch is shared with the replacement capture.
				if readCtx.Err() == nil {
					result <- s.macPriceSnapshot(ctx, raw)
				}
			}()
		case snap := <-pending:
			cancelRead()
			cancelRead, pending = nil, nil
			if !bound || wanted != s.macShortcutKeys(C.frontGamePID() != 0).price {
				continue
			}
			if opened && s.overlayWindow.IsVisible() && snap.Item != nil {
				previous := s.GetOverlaySnapshot().Item
				if previous != nil && previous.Raw == snap.Item.Raw {
					s.HideOverlay()
					opened = false
					continue
				}
			}
			s.showMacPriceSnapshot(snap)
			opened = true
		}
	}
}

// The pasteboard owner can change before it supplies text. Wait for both,
// within a bounded interval, and discard the read when the game loses focus.
func awaitMacItemCopy(ctx context.Context, changed func() bool, readText func() (string, bool)) string {
	ctx, cancel := context.WithTimeout(ctx, 900*time.Millisecond)
	defer cancel()
	tick := time.NewTicker(15 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return ""
		case <-tick.C:
			if changed() {
				if raw, ok := readText(); ok && raw != "" && ctx.Err() == nil {
					return raw
				}
			}
		}
	}
}

func (s *AppService) macPriceSnapshot(ctx context.Context, raw string) overlay.Snapshot {
	if strings.TrimSpace(raw) == "" {
		return overlay.Snapshot{Error: i18n.T("overlay.noCopy")}
	}
	catalog, err := s.overlayCatalog.Load(ctx)
	if err != nil {
		return overlay.Snapshot{Error: i18n.T("overlay.catalogFailed", err)}
	}
	item, err := overlay.ParseItemWith(raw, catalog, overlay.ParseOptions{SignedIn: s.overlayClient.SignedIn()})
	if err != nil {
		return overlay.Snapshot{Error: i18n.T("overlay.notAnItem")}
	}
	return overlay.Snapshot{Item: &item}
}
