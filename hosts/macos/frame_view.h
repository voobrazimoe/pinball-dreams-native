#import <AppKit/AppKit.h>
#import "host_logic.h"
@class PFApp;
@interface PFFrameView : NSView
@property(nonatomic,weak) PFApp *host;
@property(nonatomic,readonly) BOOL pointerInside;
/* YES when Metal and the CRT shader are ready; otherwise no CRT option. */
@property(nonatomic,readonly) BOOL metalReady;
/* 0 off, 1 Lottes Fast, 2 Hyllian, 3 Pi; drawn with Metal over the frame. */
@property(nonatomic) int crtProfile;
/* Variable refresh: every new frame goes out through Metal at once, at most
   once per game tick (71 Hz), instead of at the display's fixed refresh. */
@property(nonatomic) BOOL vrr;
- (BOOL)acceptPixels:(const uint8_t *)pixels width:(int32_t)w height:(int32_t)h stride:(int32_t)s;
@end
