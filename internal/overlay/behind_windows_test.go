//go:build windows

package overlay

import (
	"runtime"
	"syscall"
	"testing"
	"unsafe"
)

// Windows makes a hidden window the active one as it is placed or given the
// focus; with KeepBehind it does not, and a window that is shown becomes
// active all the same. The windows are on a desktop of their own, so the test
// takes the keyboard from nobody.
func TestKeepBehind(t *testing.T) {
	runtime.LockOSThread() // for good: the thread stays on that desktop
	desktop, _ := syscall.UTF16PtrFromString("MrWOverlayKeepBehindTest")
	const all = 0x10000000 // GENERIC_ALL
	d, _, err := user32.NewProc("CreateDesktopW").Call(uintptr(unsafe.Pointer(desktop)), 0, 0, 0, all, 0)
	if d == 0 {
		t.Skipf("no desktop for the test: %v", err)
	}
	if ok, _, err := user32.NewProc("SetThreadDesktop").Call(d); ok == 0 {
		t.Skipf("the desktop cannot be used: %v", err)
	}

	setActive, getActive, setFocus := user32.NewProc("SetActiveWindow"), user32.NewProc("GetActiveWindow"), user32.NewProc("SetFocus")
	kept, placing := false, false
	proc := syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		if kept {
			KeepBehind(hwnd, uint32(msg), lparam, placing)
		}
		r, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
		return r
	})
	name, _ := syscall.UTF16PtrFromString("KeepBehindTest")
	c := wndClass{proc: proc, name: name}
	c.size = uint32(unsafe.Sizeof(c))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&c))); atom == 0 {
		t.Fatal(err)
	}
	defer user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(name)), 0)
	window := func() uintptr {
		const overlapped = 0x00CF0000 // the style the framework gives its windows
		hwnd, _, err := procCreateWindowExW.Call(wsExToolWindow, uintptr(unsafe.Pointer(name)), 0, overlapped, 0, 0, 50, 50, 0, 0, 0, 0)
		if hwnd == 0 {
			t.Fatal(err)
		}
		return hwnd
	}
	const show = 5 // SW_SHOW
	game, price := window(), window()
	defer user32.NewProc("DestroyWindow").Call(game)
	defer user32.NewProc("DestroyWindow").Call(price)
	procShowWindow.Call(game, show)
	active := func() uintptr {
		hwnd, _, _ := getActive.Call()
		return hwnd
	}
	style := func() uintptr {
		s, _, _ := procGetWindowLongPtrW.Call(price, gwlStyle)
		return s
	}
	// place does what the framework does to a new window without a frame.
	place := func(x uintptr) (taken bool) {
		setActive.Call(game)
		procSetWindowPos.Call(price, 0, x, 100, 160, 160, swpFrameChange)
		if r, _ := WindowRect(price); r.Min.X != int(x) || r.Dx() != 160 {
			t.Errorf("not placed at %d: %v", x, r)
		}
		return active() == price
	}
	// close hides the window and gives it the focus, as its page does.
	close := func() (taken bool) {
		procShowWindow.Call(price, show)
		if active() != price {
			t.Error("a window that is shown did not become the active one")
		}
		procShowWindow.Call(price, swHide)
		setActive.Call(game)
		setFocus.Call(price)
		return active() == price
	}

	if !place(100) || !close() {
		t.Fatal("a hidden window is not activated here: the test shows nothing")
	}
	made := style()
	kept, placing = true, true
	if place(200) || place(200) {
		t.Error("a hidden window became the active one as it was placed")
	}
	Placed(price)
	placing = false
	if style() != made {
		t.Errorf("style %#x once it is placed, was %#x", style(), made)
	}
	if !place(300) {
		t.Error("a window that wants the keyboard did not get it as it was placed")
	}
	if close() || close() {
		t.Error("a hidden window became the active one as it was given the focus")
	}
	procShowWindow.Call(price, show)
	if on, _, _ := procIsWindowEnabled.Call(price); on == 0 || active() != price {
		t.Error("shown again it cannot be used")
	}
}
