//go:build !windows

package pad

import "time"

// Reader finds no controllers off Windows.
type Reader struct{}

func (r *Reader) Read(time.Time) (Buttons, bool) { return 0, false }
