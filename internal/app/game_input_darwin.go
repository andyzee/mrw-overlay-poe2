package app

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>

// A slash key carrying Unicode text avoids both clipboard shortcuts and
// select-all, which PoE can interpret as movement. Keep the payload small
// and check that Quartz stored it in full before posting either event.
enum { chatUnits = 16 };
typedef struct { CGKeyCode code; bool down; CGEventFlags flags; } GameKey;
static bool postGameKeys(pid_t pid, CGKeyCode key, const UniChar *text, UniCharCount length) {
    @autoreleasepool {
        if (length > chatUnits || (key == kVK_ANSI_Slash) != (length != 0)) return false;
        const GameKey press[] = {{key,true,0}, {key,false,0}};
        const GameKey copy[] = {
            {kVK_Control,true,kCGEventFlagMaskControl}, {kVK_ANSI_C,true,kCGEventFlagMaskControl},
            {kVK_ANSI_C,false,kCGEventFlagMaskControl}, {kVK_Control,false,0}
        };
        const GameKey *keys = key == kVK_ANSI_C ? copy : press;
        const int count = (key == kVK_ANSI_C ? sizeof(copy) : sizeof(press)) / sizeof(GameKey);
        CGEventRef events[sizeof(copy)/sizeof(GameKey)] = {NULL};
        bool ready = true;
        for (int i = 0; i < count; ++i) {
            events[i] = CGEventCreateKeyboardEvent(NULL, keys[i].code, keys[i].down);
            if (!events[i]) { ready = false; break; }
            CGEventSetFlags(events[i], keys[i].flags);
        }
        if (ready && length) {
            CGEventKeyboardSetUnicodeString(events[0], length, text);
            CGEventKeyboardSetUnicodeString(events[1], length, text);
            UniChar received[chatUnits];
            UniCharCount n = 0;
            CGEventKeyboardGetUnicodeString(events[0], chatUnits, &n, received);
            ready = n == length && !memcmp(text, received, length*sizeof(UniChar));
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
	"unicode/utf16"
	"unicode/utf8"
)

func postGameCopy() bool {
	pid := macFrontGamePID()
	return pid != 0 && bool(C.postGameKeys(C.pid_t(pid), C.kVK_ANSI_C, nil, 0))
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
	return utf8.ValidString(text) && strings.TrimSpace(text) != "" && !strings.ContainsAny(text, "\r\n\x00")
}

// Allow game frames for opening chat and consuming text. A failed step
// (including a focus change mid-line) must never be followed by Return.
func macChatSequence(text string, post func(uint16, []uint16) bool, wait func(time.Duration)) bool {
	if !post(C.kVK_Return, nil) {
		return false
	}
	wait(150 * time.Millisecond)
	for units := utf16.Encode([]rune(text)); len(units) > 0; {
		n := min(len(units), C.chatUnits)
		// Keep a high surrogate together with the following low surrogate.
		if units[n-1] >= 0xd800 && units[n-1] <= 0xdbff {
			n--
		}
		if !post(C.kVK_ANSI_Slash, units[:n]) {
			return false
		}
		units = units[n:]
	}
	wait(250 * time.Millisecond)
	return post(C.kVK_Return, nil)
}

func (s *AppService) postMacChat(text string) bool {
	if !macSingleLine(text) || !s.macInput.TryLock() {
		return false
	}
	defer s.macInput.Unlock()
	pid := s.macChatTarget()
	if pid == 0 {
		return false
	}
	return macChatSequence(text, func(key uint16, units []uint16) bool {
		if s.macChatTarget() != pid || !macInputReady() {
			return false
		}
		var chars *C.UniChar
		if len(units) > 0 {
			chars = (*C.UniChar)(&units[0])
		}
		return bool(C.postGameKeys(C.pid_t(pid), C.CGKeyCode(key), chars, C.UniCharCount(len(units))))
	}, time.Sleep)
}
