package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>

// WindowServer supplies desktop coordinates in logical points, with the
// primary display's upper-left corner as the origin. No image is requested.
static CGRect gameWindowBounds(pid_t pid) {
    @autoreleasepool {
        CGRect best = CGRectZero;
        CFArrayRef rows = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly |
            kCGWindowListExcludeDesktopElements, kCGNullWindowID);
        if (!rows) return best;
        for (NSDictionary *row in (NSArray *)rows) {
            if ([row[(id)kCGWindowOwnerPID] intValue] != pid ||
                [row[(id)kCGWindowLayer] intValue] != 0 ||
                [row[(id)kCGWindowAlpha] doubleValue] == 0) continue;
            CGRect r;
            if (CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)row[(id)kCGWindowBounds], &r) &&
                r.size.width * r.size.height > best.size.width * best.size.height) best = r;
        }
        CFRelease(rows);
        return best;
    }
}

// AppKit uses the opposite vertical axis. Set the whole frame in one step
// so resizes and switches between displays keep the same top-left anchor.
static void placeHUD(void *handle, int x, int y, int width, int height) {
    NSWindow *w = (NSWindow *)handle;
    NSScreen *primary = [[NSScreen screens] firstObject];
    if (!primary || !w) return;
    NSRect frame = NSMakeRect(x, NSMaxY(primary.frame) - y - height, width, height);
    if (!NSEqualRects(w.frame, frame)) [w setFrame:frame display:YES];
    if (!w.isVisible) [w orderFrontRegardless];
}
*/
import "C"

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"poe2filter/internal/campaign"
	"poe2filter/internal/filter"
)

func (s *AppService) startMacGameTools(ctx context.Context) {
	support, _ := os.UserConfigDir()
	if path := macGameLogPath(s.meta.DataDir, support); path != "" {
		s.gameLog.Store(path)
		s.whispers.Follow(path)
		s.placeCampaign()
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

// A fresh foreground check at presentation time also handles a game switch
// while a lazy WebView is being created. Loading never opens a box by itself.
func (s *AppService) watchMacCampaignHUD(ctx context.Context) {
	tick := time.NewTicker(300 * time.Millisecond)
	defer tick.Stop()
	var campaignUp, timerUp bool
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		cfg := s.GetOverlaySettings()
		pid := 0
		if cfg.Enabled && (cfg.CampaignBox || cfg.SpeedrunBox) && s.macPage.Load() == nil {
			pid = macFrontGamePID()
		}
		var notes, timer image.Rectangle
		if pid != 0 {
			id, _ := s.campaignArea.Load().(string)
			var known bool
			if cfg.CampaignBox && id != "" {
				_, _, known = campaign.Find(id)
			}
			timed := cfg.SpeedrunBox && s.speedrunShowing()
			if known || timed {
				r := C.gameWindowBounds(C.pid_t(pid))
				x, y := int(r.origin.x), int(r.origin.y)
				client := image.Rect(x, y, x+int(r.size.width), y+int(r.size.height))
				// Geometry, CSS sizes and AppKit frames are all in points even on Retina.
				if !client.Empty() {
					if known {
						notes = boxRect(client, cfg.CampaignCorner, cfg.CampaignX, cfg.CampaignY, 1, campaignBoxWidth, s.boxHeight("campaign")).Intersect(client)
					}
					if timed {
						timer = boxRect(client, cfg.SpeedrunCorner, cfg.SpeedrunX, cfg.SpeedrunY, 1, speedrunBoxWidth, s.boxHeight("speedrun")).Intersect(client)
					}
				}
			}
		}
		if notes.Empty() && timer.Empty() && !campaignUp && !timerUp {
			continue
		}
		application.InvokeSync(func() {
			if pid == 0 || macFrontGamePID() != pid || s.macPage.Load() != nil {
				notes, timer = image.Rectangle{}, image.Rectangle{}
			}
			campaignUp = s.presentMacHUD(s.campaignBoxWindow, notes, campaignUp)
			timerUp = s.presentMacHUD(s.speedrunBoxWindow, timer, timerUp)
		})
	}
}

func (s *AppService) presentMacHUD(pg *page, r image.Rectangle, wasUp bool) bool {
	if r.Empty() {
		if wasUp {
			pg.Hide()
		}
		return false
	}
	if !s.pages.open(pg, nil) {
		return false
	}
	C.placeHUD(pg.NativeWindow(), C.int(r.Min.X), C.int(r.Min.Y), C.int(r.Dx()), C.int(r.Dy()))
	return true
}
