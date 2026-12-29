#import "scan_darwin.h"
#import <AppKit/AppKit.h>
#import <ScreenCaptureKit/ScreenCaptureKit.h>
#import <Vision/Vision.h>
#import <CoreImage/CoreImage.h>

static NSString *const gameBundleID = @"com.GGG.PathOfExile2";

pid_t frontGamePID(void) {
    @autoreleasepool {
        NSRunningApplication *app = NSWorkspace.sharedWorkspace.frontmostApplication;
        return [app.bundleIdentifier isEqualToString:gameBundleID] ? app.processIdentifier : 0;
    }
}

bool gameRunning(void) {
    @autoreleasepool {
        return [NSRunningApplication runningApplicationsWithBundleIdentifier:gameBundleID].count > 0;
    }
}

// Window metadata is enough for HUD placement, even without capture access.
GameFrame gameFrame(pid_t pid) {
    @autoreleasepool {
        GameFrame best = {.pid = pid, .scale = 1};
        if (!pid) return best;
        CFArrayRef rows = CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly |
            kCGWindowListExcludeDesktopElements, kCGNullWindowID);
        if (!rows) return best;
        for (NSDictionary *row in (NSArray *)rows) {
            if ([row[(id)kCGWindowOwnerPID] intValue] != pid ||
                [row[(id)kCGWindowLayer] intValue] != 0 ||
                [row[(id)kCGWindowAlpha] doubleValue] == 0) continue;
            CGRect r;
            if (CGRectMakeWithDictionaryRepresentation((CFDictionaryRef)row[(id)kCGWindowBounds], &r) &&
                r.size.width * r.size.height > best.frame.size.width * best.frame.size.height) {
                best.frame = r;
                best.window = [row[(id)kCGWindowNumber] unsignedIntValue];
            }
        }
        CFRelease(rows);
        CGDirectDisplayID display;
        uint32_t count = 0;
        CGPoint center = CGPointMake(CGRectGetMidX(best.frame), CGRectGetMidY(best.frame));
        if (best.window && CGGetDisplaysWithPoint(center, 1, &display, &count) == kCGErrorSuccess && count) {
            CGDisplayModeRef mode = CGDisplayCopyDisplayMode(display);
            if (mode) {
                if (CGDisplayModeGetPixelWidth(mode) >= 2 * CGDisplayModeGetWidth(mode)) best.scale = 2;
                CGDisplayModeRelease(mode);
            }
        }
        return best;
    }
}

CGPoint cursorPoint(void) {
    CGEventRef event = CGEventCreate(NULL);
    if (!event) return CGPointMake(NAN, NAN);
    CGPoint point = CGEventGetLocation(event);
    CFRelease(event);
    return point;
}

bool captureReady(void) {
    return CGPreflightScreenCaptureAccess();
}

bool requestCapture(void) {
    return captureReady() || CGRequestScreenCaptureAccess();
}

// A completion can arrive after a timeout. Only native storage is retained
// by the blocks. No Go memory escapes the synchronous call.
@interface MRWFrameResult : NSObject <SCStreamOutput> {
@public
    dispatch_semaphore_t done;
    CGImageRef image;
    BOOL consumed;
}
@end

@implementation MRWFrameResult
- (instancetype)init {
    if ((self = [super init])) done = dispatch_semaphore_create(0);
    return self;
}
// Ventura predates SCScreenshotManager. Take the first complete frame
// from a bounded window-only stream on a serial queue.
- (void)stream:(SCStream *)stream didOutputSampleBuffer:(CMSampleBufferRef)sample ofType:(SCStreamOutputType)type {
    @autoreleasepool {
        if (consumed || type != SCStreamOutputTypeScreen || !CMSampleBufferIsValid(sample)) return;
        NSArray *attachments = (NSArray *)CMSampleBufferGetSampleAttachmentsArray(sample, false);
        NSNumber *status = [attachments.firstObject objectForKey:SCStreamFrameInfoStatus];
        CVPixelBufferRef buffer = CMSampleBufferGetImageBuffer(sample);
        if (!status || status.integerValue != SCFrameStatusComplete || !buffer) return;
        consumed = YES;
        CIImage *frame = [CIImage imageWithCVPixelBuffer:buffer];
        image = [[CIContext contextWithOptions:nil] createCGImage:frame fromRect:frame.extent];
        [stream stopCaptureWithCompletionHandler:nil];
        dispatch_semaphore_signal(done);
    }
}
- (void)dealloc {
    if (image) CGImageRelease(image);
    dispatch_release(done);
    [super dealloc];
}
@end

static void fetchWindow(GameFrame target, MRWFrameResult *result) {
    dispatch_time_t deadline = dispatch_time(DISPATCH_TIME_NOW, 3*NSEC_PER_SEC);
    [SCShareableContent getShareableContentExcludingDesktopWindows:YES onScreenWindowsOnly:YES
        completionHandler:^(SCShareableContent *content, NSError *error) {
        @autoreleasepool {
            for (SCWindow *window in content.windows) {
                if (window.windowID != target.window || window.owningApplication.processID != target.pid ||
                    ![window.owningApplication.bundleIdentifier isEqualToString:gameBundleID]) continue;
                if (frontGamePID() != target.pid) break;
                SCContentFilter *filter = [[[SCContentFilter alloc] initWithDesktopIndependentWindow:window] autorelease];
                SCStreamConfiguration *config = [[[SCStreamConfiguration alloc] init] autorelease];
                config.width = target.frame.size.width * target.scale;
                config.height = target.frame.size.height * target.scale;
                config.showsCursor = NO;
                if (@available(macOS 14.0, *)) {
                    config.ignoreShadowsSingleWindow = YES;
                    config.ignoreGlobalClipSingleWindow = YES;
                    [SCScreenshotManager captureImageWithFilter:filter configuration:config
                        completionHandler:^(CGImageRef image, NSError *failure) {
                        if (image && !failure) result->image = CGImageRetain(image);
                        dispatch_semaphore_signal(result->done);
                    }];
                    return;
                }
                SCStream *stream = [[[SCStream alloc] initWithFilter:filter configuration:config delegate:nil] autorelease];
                dispatch_queue_t queue = dispatch_queue_create("mrw.frame", DISPATCH_QUEUE_SERIAL);
                NSError *setupError = nil;
                BOOL added = [stream addStreamOutput:result type:SCStreamOutputTypeScreen sampleHandlerQueue:queue error:&setupError];
                dispatch_release(queue);
                if (!added) break;
                [stream startCaptureWithCompletionHandler:^(NSError *failure) {
                    if (failure) dispatch_semaphore_signal(result->done);
                }];
                dispatch_after(deadline, dispatch_get_global_queue(QOS_CLASS_USER_INITIATED, 0), ^{
                    [stream stopCaptureWithCompletionHandler:nil];
                    [stream removeStreamOutput:result type:SCStreamOutputTypeScreen error:NULL];
                });
                return;
            }
            dispatch_semaphore_signal(result->done);
        }
    }];
}

bool copyGamePixels(GameFrame target, int x, int y, int width, int height, void *pixels) {
    @autoreleasepool {
        if (!target.window || !captureReady() || frontGamePID() != target.pid) return false;
        MRWFrameResult *result = [[[MRWFrameResult alloc] init] autorelease];
        fetchWindow(target, result);
        if (dispatch_semaphore_wait(result->done, dispatch_time(DISPATCH_TIME_NOW, 3*NSEC_PER_SEC))) return false;
        if (!result->image || frontGamePID() != target.pid) return false;
        GameFrame now = gameFrame(target.pid);
        if (now.window != target.window || now.scale != target.scale || !CGRectEqualToRect(now.frame,target.frame)) return false;
        if (CGImageGetWidth(result->image) != (size_t)target.frame.size.width * target.scale ||
            CGImageGetHeight(result->image) != (size_t)target.frame.size.height * target.scale) return false;
        CGImageRef crop = CGImageCreateWithImageInRect(result->image, CGRectMake(x,y,width,height));
        if (!crop) return false;
        CGColorSpaceRef rgb = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
        CGContextRef ctx = CGBitmapContextCreate(pixels, width, height, 8, 4*width, rgb,
            kCGBitmapByteOrder32Big | kCGImageAlphaPremultipliedLast);
        CGColorSpaceRelease(rgb);
        if (ctx) {
            CGContextDrawImage(ctx, CGRectMake(0,0,width,height), crop);
            CGContextRelease(ctx);
        }
        CGImageRelease(crop);
        return ctx != NULL;
    }
}

static NSString *languageFor(VNRecognizeTextRequest *request, const char *tag) {
    NSString *wanted = [NSString stringWithUTF8String:tag];
    NSArray *languages = [request supportedRecognitionLanguagesAndReturnError:NULL];
    if ([languages containsObject:wanted]) return wanted;
    NSString *prefix = [[[wanted componentsSeparatedByString:@"-"] firstObject] stringByAppendingString:@"-"];
    for (NSString *language in languages) {
        if ([language hasPrefix:prefix]) return language;
    }
    return nil;
}

bool supportedLanguage(const char *tag) {
    @autoreleasepool {
        VNRecognizeTextRequest *request = [[[VNRecognizeTextRequest alloc] init] autorelease];
        request.recognitionLevel = VNRequestTextRecognitionLevelAccurate;
        return languageFor(request, tag) != nil;
    }
}

// Vision returns normalized bottom-left boxes. The shared readers consume
// top-left pixels, relative to the exact crop passed to the recognizer.
char *visionLines(const unsigned char *pixels, int width, int height, const char *tag) {
    @autoreleasepool {
        CFDataRef data = CFDataCreate(NULL, pixels, (CFIndex)width*height*4);
        CGDataProviderRef provider = CGDataProviderCreateWithCFData(data);
        CFRelease(data);
        CGColorSpaceRef rgb = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
        CGImageRef image = CGImageCreate(width,height,8,32,width*4,rgb,
            kCGBitmapByteOrder32Little | kCGImageAlphaPremultipliedFirst,provider,NULL,false,kCGRenderingIntentDefault);
        CGColorSpaceRelease(rgb);
        CGDataProviderRelease(provider);
        if (!image) return NULL;
        VNImageRequestHandler *handler = [[[VNImageRequestHandler alloc] initWithCGImage:image options:@{}] autorelease];
        CGImageRelease(image);
        VNRecognizeTextRequest *request = [[[VNRecognizeTextRequest alloc] init] autorelease];
        request.recognitionLevel = VNRequestTextRecognitionLevelAccurate;
        request.usesLanguageCorrection = NO;
        request.minimumTextHeight = 0.002;
        NSString *language = languageFor(request,tag);
        if (language && ![language isEqualToString:@"en-US"]) request.recognitionLanguages = @[language,@"en-US"];
        else request.recognitionLanguages = @[@"en-US"];
        NSError *error = nil;
        if (![handler performRequests:@[request] error:&error]) return NULL;
        NSMutableArray *lines = [NSMutableArray array];
        for (VNRecognizedTextObservation *observation in request.results) {
            NSString *text = [observation topCandidates:1].firstObject.string;
            if (!text.length) continue;
            CGRect box = observation.boundingBox;
            [lines addObject:@{@"Text":text, @"X":@(CGRectGetMinX(box)*width),
                @"Y":@((1-CGRectGetMaxY(box))*height), @"W":@(box.size.width*width), @"H":@(box.size.height*height)}];
        }
        NSData *json = [NSJSONSerialization dataWithJSONObject:lines options:0 error:&error];
        return json ? strndup(json.bytes, json.length) : NULL;
    }
}
