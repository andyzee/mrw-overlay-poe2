package overlay

/*
#include "grip_darwin.h"
*/
import "C"

import (
	"image"
	"unsafe"
)

// Render the same four dots as Windows, at Retina resolution. AppKit copies
// the pixels once per panel. All grip operations run on the AppKit thread.
var (
	gripNormal = gripPicture(GripWidth*2, GripHeight*2, false)
	gripHover  = gripPicture(GripWidth*2, GripHeight*2, true)
)

func ShowMacGrip(owner unsafe.Pointer, frame, client image.Rectangle) {
	rect := func(r image.Rectangle) C.CGRect {
		return C.CGRectMake(C.CGFloat(r.Min.X), C.CGFloat(r.Min.Y), C.CGFloat(r.Dx()), C.CGFloat(r.Dy()))
	}
	C.showHUDGrip(owner, rect(frame), rect(client), unsafe.Pointer(&gripNormal.Pix[0]),
		unsafe.Pointer(&gripHover.Pix[0]), GripWidth*2, GripHeight*2)
}

func HideMacGrip(owner unsafe.Pointer) { C.hideHUDGrip(owner) }

// ReadMacGrip reports a live drag or consumes a completed one. The client
// rectangle at release is needed even if the player just switched apps.
func ReadMacGrip(owner unsafe.Pointer) (dragging bool, savedClient image.Rectangle) {
	var r C.CGRect
	dragging = bool(C.readHUDGrip(owner, &r))
	x, y := int(r.origin.x), int(r.origin.y)
	return dragging, image.Rect(x, y, x+int(r.size.width), y+int(r.size.height))
}
