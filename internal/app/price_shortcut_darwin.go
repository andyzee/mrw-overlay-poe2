package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>

static pid_t frontGamePID(void) {
	@autoreleasepool {
		NSRunningApplication *app = [[NSWorkspace sharedWorkspace] frontmostApplication];
		return [app.bundleIdentifier isEqualToString:@"com.GGG.PathOfExile2"] ? app.processIdentifier : 0;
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
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/i18n"
	"poe2filter/internal/overlay"
)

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

func (s *AppService) macPriceKey() string {
	s.overlayMu.RLock()
	// The shortcut recorder belongs to the settings app. The frontmost-game
	// check also releases the shortcut whenever that recorder can receive input.
	enabled := s.overlaySettings.Enabled
	key := s.overlaySettings.Hotkey
	s.overlayMu.RUnlock()
	if enabled && C.frontGamePID() != 0 {
		return macAccelerator(key)
	}
	return ""
}

// Only the registered shortcut reads the pasteboard. Switching apps releases
// the key and invalidates any catalog lookup still in flight.
func (s *AppService) watchMacPriceShortcut(ctx context.Context) {
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	press := make(chan string, 1)
	var pending <-chan overlay.Snapshot
	var lastCopy C.long
	var wanted string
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
		case <-tick.C:
			key := s.macPriceKey()
			if key == wanted {
				continue
			}
			if cancelRead != nil {
				cancelRead()
				cancelRead = nil
			}
			if bound {
				_ = s.app.GlobalShortcut.Unregister(wanted)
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
				s.showOverlaySnapshot(overlay.Snapshot{Error: err.Error()})
				opened = true
			} else {
				bound = true
			}
		case key := <-press:
			if key != wanted || !bound || key != s.macPriceKey() {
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
				s.showOverlaySnapshot(overlay.Snapshot{Error: i18n.T("overlay.macCopyAccess")})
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
			if !bound || wanted != s.macPriceKey() {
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
			s.showOverlaySnapshot(snap)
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
