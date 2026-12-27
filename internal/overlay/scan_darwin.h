#include <CoreGraphics/CoreGraphics.h>
#include <stdbool.h>
#include <stdlib.h>

typedef struct {
    pid_t pid;
    CGWindowID window;
    CGRect frame;
    int scale;
} GameFrame;

pid_t frontGamePID(void);
bool gameRunning(void);
GameFrame gameFrame(pid_t pid);
bool captureReady(void);
bool requestCapture(void);
bool copyGamePixels(GameFrame target, int x, int y, int width, int height, void *pixels);
CGPoint cursorPoint(void);
bool supportedLanguage(const char *tag);
char *visionLines(const unsigned char *pixels, int width, int height, const char *tag);
