package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>

// Preserve all representations, including files and images. If a promised
// representation cannot be read, leave the pasteboard and the game alone.
static NSArray *savePasteboard(NSPasteboard *pb) {
    NSMutableArray *saved = [NSMutableArray array];
    for (NSPasteboardItem *item in pb.pasteboardItems) {
        NSPasteboardItem *copy = [[[NSPasteboardItem alloc] init] autorelease];
        for (NSString *type in item.types) {
            NSData *data = [item dataForType:type];
            if (!data || ![copy setData:data forType:type]) return nil;
        }
        [saved addObject:copy];
    }
    return saved;
}

static void restoreChatPasteboard(void *saved, long owned) {
    @autoreleasepool {
        NSPasteboard *pb = [NSPasteboard generalPasteboard];
        NSArray *items = (NSArray *)saved;
        if (pb.changeCount == owned) {
            [pb clearContents];
            if (items.count) [pb writeObjects:items];
        }
        [items release];
    }
}

static void *prepareChatPasteboard(const char *text, long *owned) {
    @autoreleasepool {
        NSPasteboard *pb = [NSPasteboard generalPasteboard];
        long before = pb.changeCount;
        NSArray *items = savePasteboard(pb);
        if (!items || pb.changeCount != before) return NULL;
        [items retain];
        *owned = [pb clearContents];
        if (![pb setString:[NSString stringWithUTF8String:text] forType:NSPasteboardTypeString]) {
            restoreChatPasteboard(items, *owned);
            return NULL;
        }
        *owned = pb.changeCount;
        return items;
    }
}

// Keep the entire sequence aimed at the same game process. Explicit
// flags prevent the physical shortcut's Option modifier leaking through.
typedef struct { CGKeyCode code; bool down; bool control; } GameKey;
static bool postGameKeys(pid_t pid, long owned, const char *text) {
    @autoreleasepool {
        const GameKey copy[] = {
            {kVK_Control,true,true}, {kVK_ANSI_C,true,true},
            {kVK_ANSI_C,false,true}, {kVK_Control,false,false}
        };
        const GameKey chat[] = {
            {kVK_Return,true,false}, {kVK_Return,false,false},
            {kVK_Control,true,true}, {kVK_ANSI_A,true,true}, {kVK_ANSI_A,false,true},
            {kVK_ANSI_V,true,true}, {kVK_ANSI_V,false,true}, {kVK_Control,false,false},
            {kVK_Return,true,false}, {kVK_Return,false,false}
        };
        const GameKey *keys = text ? chat : copy;
        const int count = (text ? sizeof(chat) : sizeof(copy)) / sizeof(GameKey);
        CGEventRef events[sizeof(chat)/sizeof(GameKey)] = {NULL};
        bool ready = true;
        for (int i = 0; i < count; ++i) {
            events[i] = CGEventCreateKeyboardEvent(NULL, keys[i].code, keys[i].down);
            if (!events[i]) { ready = false; break; }
            CGEventSetFlags(events[i], keys[i].control ? kCGEventFlagMaskControl : 0);
        }
        if (text) {
            NSPasteboard *pb = [NSPasteboard generalPasteboard];
            ready = ready && pb.changeCount == owned && [[pb stringForType:NSPasteboardTypeString]
                isEqualToString:[NSString stringWithUTF8String:text]];
        }
        ready = ready && [[NSWorkspace sharedWorkspace] frontmostApplication].processIdentifier == pid;
        for (int i = 0; i < count && events[i]; ++i) {
            if (ready) CGEventPostToPid(pid, events[i]);
            CFRelease(events[i]);
        }
        return ready;
    }
}
*/
import "C"

import (
	"strings"
	"time"
	"unsafe"
)

func postGameCopy() bool {
	pid := macFrontGamePID()
	return pid != 0 && bool(C.postGameKeys(C.pid_t(pid), 0, nil))
}

func macInputReady() bool { return bool(C.CGPreflightPostEventAccess()) }

// Look up the current line rather than capturing its text at registration.
func (s *AppService) macChatLine(p macPress) string {
	s.overlayMu.RLock()
	defer s.overlayMu.RUnlock()
	cfg := s.overlaySettings
	if !cfg.ChatEnabled || s.hotkeyCapture || s.macPage.Load() != nil {
		return ""
	}
	i := p.action - macChatStart
	commands := cfg.ChatCommands()
	if i < 0 || i >= len(commands) || macAccelerator(commands[i].Hotkey) != p.key {
		return ""
	}
	return commands[i].Text
}

func (s *AppService) macChatTarget() int {
	if s.macPage.Load() != nil || s.meta.TestMode {
		return 0
	}
	s.overlayMu.RLock()
	capture := s.hotkeyCapture
	s.overlayMu.RUnlock()
	if capture || (s.overlayWindow != nil && s.overlayWindow.IsFocused()) {
		return 0
	}
	return macFrontGamePID()
}

func macSingleLine(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.ContainsAny(text, "\r\n\x00")
}

func (s *AppService) postMacChat(text string) bool {
	if !macSingleLine(text) || !s.macInput.TryLock() {
		return false
	}
	defer s.macInput.Unlock()
	pid := s.macChatTarget()
	if pid == 0 || !macInputReady() {
		return false
	}
	line := C.CString(text)
	defer C.free(unsafe.Pointer(line))
	var owned C.long
	saved := C.prepareChatPasteboard(line, &owned)
	if saved == nil {
		return false
	}
	defer C.restoreChatPasteboard(saved, owned)
	if s.macChatTarget() != pid || !bool(C.postGameKeys(C.pid_t(pid), owned, line)) {
		return false
	}
	time.Sleep(400 * time.Millisecond)
	return true
}
