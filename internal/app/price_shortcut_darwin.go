package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static bool poeIsFrontmost(void) {
	@autoreleasepool {
		return [[[NSWorkspace sharedWorkspace] frontmostApplication].bundleIdentifier
			isEqualToString:@"com.GGG.PathOfExile2"];
	}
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

func (s *AppService) macPriceKey() string {
	s.overlayMu.RLock()
	// The shortcut recorder belongs to the settings app. The frontmost-game
	// check also releases the shortcut whenever that recorder can receive input.
	enabled := s.overlaySettings.Enabled
	key := s.overlaySettings.Hotkey
	s.overlayMu.RUnlock()
	if enabled && bool(C.poeIsFrontmost()) {
		return key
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
	var bound, opened bool
	for {
		select {
		case <-ctx.Done():
			return // Wails releases its shortcuts on shutdown.
		case <-tick.C:
			key := s.macPriceKey()
			if key == wanted {
				continue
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
			copyNumber := C.pasteboardChangeCount()
			if opened && copyNumber == lastCopy && s.overlayWindow.IsVisible() {
				s.HideOverlay()
				opened, pending = false, nil
				continue
			}
			lastCopy = copyNumber
			raw, _ := s.app.Clipboard.Text()
			result := make(chan overlay.Snapshot, 1)
			pending = result
			go func() { result <- s.macPriceSnapshot(ctx, raw) }()
		case snap := <-pending:
			pending = nil
			if bound && wanted == s.macPriceKey() {
				s.showOverlaySnapshot(snap)
				opened = true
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
