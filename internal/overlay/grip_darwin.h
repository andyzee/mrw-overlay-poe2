#include <CoreGraphics/CoreGraphics.h>
#include <stdbool.h>

void showHUDGrip(void *owner, CGRect frame, CGRect client, const void *normal, const void *hover, int width, int height);
void hideHUDGrip(void *owner);
bool readHUDGrip(void *owner, CGRect *savedClient);
