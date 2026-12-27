//go:build windows

package pad

import (
	"syscall"
	"time"
	"unsafe"
)

var procGetState = syscall.NewLazyDLL("xinput1_4.dll").NewProc("XInputGetState")

// state is XINPUT_STATE.
type state struct {
	packet         uint32
	buttons        uint16
	lt, rt         uint8
	lx, ly, rx, ry int16
}

// Reader reads the connected controllers. Asking for one that is not there
// is slow, so the empty places are looked at only now and then.
type Reader struct {
	there [4]bool
	asked time.Time
}

const askEvery = 3 * time.Second

// Read is the buttons down on any controller; ok is false with none
// connected.
func (r *Reader) Read(now time.Time) (down Buttons, ok bool) {
	if procGetState.Find() != nil {
		return 0, false
	}
	ask := now.Sub(r.asked) >= askEvery
	if ask {
		r.asked = now
	}
	for i := range r.there {
		if !r.there[i] && !ask {
			continue
		}
		var s state
		code, _, _ := procGetState.Call(uintptr(i), uintptr(unsafe.Pointer(&s)))
		r.there[i] = code == 0
		if code != 0 {
			continue
		}
		ok = true
		down |= Buttons(s.buttons) & (Up | Down | Left | Right | Start | Back | L3 | R3 | LB | RB | A | B | X | Y)
		down |= stickDirection(s.lx, s.ly)
		const pulled = 80 // of 255
		if s.lt > pulled {
			down |= LT
		}
		if s.rt > pulled {
			down |= RT
		}
	}
	return down, ok
}
