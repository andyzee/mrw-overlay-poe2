//go:build windows

package overlay

import (
	"sync"
	"unsafe"
)

const (
	wmWindowPosChanging = 0x0046
	wmWindowPosChanged  = 0x0047

	gwlStyle = ^uintptr(15) // -16
	wsChild  = 0x40000000

	swpHideWindow = 0x0080
)

var (
	procEnableWindow    = user32.NewProc("EnableWindow")
	procIsWindowEnabled = user32.NewProc("IsWindowEnabled")
)

// windowPos is what a window is told as it is placed, shown or hidden
// (WINDOWPOS).
type windowPos struct {
	hwnd, after uintptr
	x, y, w, h  int32
	flags       uint32
}

// disabled are the windows KeepBehind disabled, by their handle.
var disabled sync.Map

// KeepBehind is told of every message to hwnd, one of the app's windows,
// before it is handled, and has the window leave the keyboard with the game
// while it is not on screen.
//
// The framework places a new window, still hidden, without saying that it is
// not to be activated: Windows puts it in front, and the game loses the
// keyboard to a window nobody sees. By the time the window is asked it is too
// late to say so, its style WS_EX_NOACTIVATE changes nothing, and activation
// refused by a hook takes the keyboard from the game all the same. Only a
// child window is never activated. So with placing set, while a window that
// is to stay behind is made, it is one for as long as it is being placed.
//
// And as a window with the focus is hidden, its page hands the focus back to
// it, which puts it in front again, over the game that has just come forward.
// Disabled while it is hidden, it cannot be given the focus.
func KeepBehind(hwnd uintptr, msg uint32, lparam uintptr, placing bool) {
	switch msg {
	case wmWindowPosChanging:
		if lparam != 0 && (*windowPos)(unsafe.Pointer(lparam)).flags&swpShowWindow != 0 {
			if _, ours := disabled.LoadAndDelete(hwnd); ours {
				procEnableWindow.Call(hwnd, 1)
			}
		} else if placing && !WindowVisible(hwnd) {
			setChild(hwnd, true)
		}
	case wmWindowPosChanged:
		if placing {
			setChild(hwnd, false)
		}
		if lparam != 0 && (*windowPos)(unsafe.Pointer(lparam)).flags&swpHideWindow != 0 {
			if on, _, _ := procIsWindowEnabled.Call(hwnd); on != 0 {
				disabled.Store(hwnd, true)
				procEnableWindow.Call(hwnd, 0)
			}
		}
	case wmNCDestroy:
		disabled.Delete(hwnd)
	}
}

// Placed ends what KeepBehind did to hwnd while it was placed: Windows does
// not tell a window that was placed where it already stood.
func Placed(hwnd uintptr) { setChild(hwnd, false) }

func setChild(hwnd uintptr, on bool) {
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyle)
	want := style &^ wsChild
	if on {
		want |= wsChild
	}
	if want != style {
		procSetWindowLongPtrW.Call(hwnd, gwlStyle, want)
	}
}
