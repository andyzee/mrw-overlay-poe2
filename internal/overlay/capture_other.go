//go:build !windows

package overlay

import "errors"

func CopyItem() error           { return errors.New("item copy is only supported on Windows") }
func AltDown() bool             { return false }
func CopyUnderAlt() bool        { return false }
func ClipboardSequence() uint32 { return 0 }
func CopyAdvancedItem() (release func(), err error) {
	return func() {}, errors.New("advanced item copy is only supported on Windows")
}
func PasteChatLine() {}
