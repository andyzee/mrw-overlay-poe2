#import "grip_darwin.h"
#import <AppKit/AppKit.h>

// The game and Go use a top-left origin in points. AppKit uses bottom-left.
static NSRect appKitRect(CGRect r) {
    r.origin.y = NSMaxY(NSScreen.screens.firstObject.frame) - NSMaxY(r);
    return r;
}

static NSImage *gripImage(const void *pixels, int width, int height) {
    NSBitmapImageRep *rep = [[NSBitmapImageRep alloc] initWithBitmapDataPlanes:NULL
        pixelsWide:width pixelsHigh:height bitsPerSample:8 samplesPerPixel:4 hasAlpha:YES
        isPlanar:NO colorSpaceName:NSDeviceRGBColorSpace bytesPerRow:width*4 bitsPerPixel:32];
    memcpy(rep.bitmapData, pixels, width*height*4);
    NSImage *image = [[[NSImage alloc] initWithSize:NSMakeSize(width/2, height/2)] autorelease];
    [image addRepresentation:rep];
    [rep release];
    return image;
}

// A child panel follows its HUD without making the click-through HUD take
// input. AppKit delivers the drag and release even outside the small handle.
@interface MRWGripView : NSView {
    NSPoint from, start;
    BOOL hover;
}
@property(retain) NSImage *normal, *highlight;
@property NSRect client;
@property BOOL dragging, moved;
@end

@implementation MRWGripView
- (void)dealloc {
    [_normal release];
    [_highlight release];
    [super dealloc];
}
- (BOOL)acceptsFirstMouse:(NSEvent *)event { return YES; }
- (BOOL)mouseDownCanMoveWindow { return NO; }
- (void)mouseEntered:(NSEvent *)event { hover = YES; [self setNeedsDisplay:YES]; }
- (void)mouseExited:(NSEvent *)event { hover = NO; [self setNeedsDisplay:YES]; }
- (void)drawRect:(NSRect)dirty {
    // A nonzero alpha also makes the padding a mouse target.
    [[NSColor colorWithWhite:0 alpha:0.02] setFill];
    NSRectFill(self.bounds);
    NSImage *icon = hover || _dragging ? _highlight : _normal;
    [icon drawAtPoint:NSMakePoint(NSMidX(self.bounds)-icon.size.width/2,
        NSMidY(self.bounds)-icon.size.height/2) fromRect:NSZeroRect
        operation:NSCompositingOperationSourceOver fraction:1];
}
- (void)mouseDown:(NSEvent *)event {
    start = self.window.parentWindow.frame.origin;
    from = [self.window convertPointToScreen:event.locationInWindow];
    _dragging = YES;
    [self setNeedsDisplay:YES];
}
- (void)mouseDragged:(NSEvent *)event {
    NSWindow *box = self.window.parentWindow;
    if (!_dragging || !box) return;
    NSPoint p = [self.window convertPointToScreen:event.locationInWindow];
    NSRect bounds = appKitRect(_client);
    NSPoint pos = NSMakePoint(round(start.x+p.x-from.x), round(start.y+p.y-from.y));
    pos.x = MAX(NSMinX(bounds), MIN(pos.x, NSMaxX(bounds)-NSWidth(box.frame)));
    pos.y = MAX(NSMinY(bounds), MIN(pos.y, NSMaxY(bounds)-NSHeight(box.frame)));
    [box setFrameOrigin:pos];
    _moved = YES;
}
- (void)mouseUp:(NSEvent *)event {
    if (_dragging && _moved) [self mouseDragged:event];
    _dragging = NO;
    [self setNeedsDisplay:YES];
}
@end

static NSWindow *gripPanel(NSWindow *owner) {
    for (NSWindow *child in owner.childWindows)
        if ([child.contentView isKindOfClass:MRWGripView.class]) return child;
    return nil;
}

void showHUDGrip(void *handle, CGRect frame, CGRect client, const void *normal,
                 const void *hover, int width, int height) {
    NSWindow *owner = handle;
    NSWindow *panel = gripPanel(owner);
    NSRect rect = appKitRect(frame);
    if (!panel) {
        panel = [[[NSPanel alloc] initWithContentRect:rect
            styleMask:NSWindowStyleMaskBorderless | NSWindowStyleMaskNonactivatingPanel
            backing:NSBackingStoreBuffered defer:NO] autorelease];
        panel.releasedWhenClosed = NO;
        panel.hidesOnDeactivate = NO;
        panel.hasShadow = NO;
        panel.opaque = NO;
        panel.backgroundColor = NSColor.clearColor;
        panel.level = owner.level;
        panel.collectionBehavior = owner.collectionBehavior;
        MRWGripView *view = [[[MRWGripView alloc] initWithFrame:panel.contentView.bounds] autorelease];
        view.normal = gripImage(normal, width, height);
        view.highlight = gripImage(hover, width, height);
        [view addTrackingArea:[[[NSTrackingArea alloc] initWithRect:NSZeroRect
            options:NSTrackingActiveAlways | NSTrackingMouseEnteredAndExited | NSTrackingInVisibleRect
            owner:view userInfo:nil] autorelease]];
        panel.contentView = view;
        [owner addChildWindow:panel ordered:NSWindowAbove];
    }
    ((MRWGripView *)panel.contentView).client = client;
    if (!NSEqualRects(panel.frame, rect)) [panel setFrame:rect display:YES];
    if (!panel.isVisible) [panel orderFrontRegardless];
}

void hideHUDGrip(void *handle) {
    NSWindow *owner = handle;
    NSWindow *panel = gripPanel(owner);
    if (panel) {
        [panel orderOut:nil];
        [owner removeChildWindow:panel];
    }
}

bool readHUDGrip(void *handle, CGRect *savedClient) {
    MRWGripView *view = (MRWGripView *)gripPanel(handle).contentView;
    if (view.dragging) return true;
    if (view.moved) {
        *savedClient = view.client;
        view.moved = NO;
    }
    return false;
}
