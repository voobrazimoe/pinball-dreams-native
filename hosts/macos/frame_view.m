#import "frame_view.h"
#import "app.h"
#import <mach/mach_time.h>
#import <stdlib.h>
#import <string.h>
#import <QuartzCore/QuartzCore.h>
#import <Metal/Metal.h>
#import "crt_shader.h"
@implementation PFFrameView {
    CGImageRef _image;
    int32_t _width, _height;
    CALayer *_frameLayer;
    NSTrackingArea *_tracking;
    /* CRT: the unfiltered frame as a texture, drawn by the shared shader into a
       Metal layer placed exactly over the frame layer. Without Metal the frame
       layer alone is used and the CRT option is hidden. */
    id<MTLDevice> _device;
    id<MTLCommandQueue> _queue;
    id<MTLRenderPipelineState> _pipeline;
    /* Frames rotate through three textures. A texture is rewritten only after
       the GPU has finished the last draw that read it, so a frame is never
       updated while it is on its way to the screen. */
    id<MTLTexture> _textures[3];
    id<MTLCommandBuffer> _readers[3];
    int _current;
    CAMetalLayer *_crtLayer;
}
@synthesize crtProfile=_crtProfile, vrr=_vrr;
- (BOOL)metalReady { return _pipeline!=nil; }
- (void)setupMetal {
    if (getenv("PF_MACOS_METAL") && !strcmp(getenv("PF_MACOS_METAL"),"0")) return;
    id<MTLDevice> device=MTLCreateSystemDefaultDevice();
    if (!device) { NSLog(@"Metal unavailable: CRT option hidden"); return; }
    NSError *error=nil;
    id<MTLLibrary> library=[device newLibraryWithSource:@(pf_crt_metal_source) options:nil error:&error];
    MTLRenderPipelineDescriptor *pipe=[MTLRenderPipelineDescriptor new];
    pipe.vertexFunction=[library newFunctionWithName:@"pf_crt_vertex"];
    pipe.fragmentFunction=[library newFunctionWithName:@"pf_crt_fragment"];
    pipe.colorAttachments[0].pixelFormat=MTLPixelFormatBGRA8Unorm;
    id<MTLRenderPipelineState> pipeline=(library && pipe.vertexFunction && pipe.fragmentFunction) ?
        [device newRenderPipelineStateWithDescriptor:pipe error:&error] : nil;
    if (!pipeline) { NSLog(@"Metal CRT shader unavailable: %@",error); return; }
    _device=device; _queue=[device newCommandQueue]; _pipeline=_queue ? pipeline : nil;
}
- (void)setVrr:(BOOL)vrr {
    if (vrr==_vrr) return;
    _vrr=vrr;
    if (_crtLayer) _crtLayer.presentsWithTransaction=!vrr;
    self.needsDisplay=YES;
}
- (void)setCrtProfile:(int)profile {
    if (profile==_crtProfile) return;
    _crtProfile=profile;
    self.needsDisplay=YES;
}
- (BOOL)isFlipped { return YES; }
- (BOOL)isOpaque { return YES; }
- (BOOL)acceptsFirstResponder { return YES; }
- (BOOL)pointerInside {
    NSPoint p=[self convertPoint:self.window.mouseLocationOutsideOfEventStream fromView:nil];
    return self.window.isKeyWindow && NSPointInRect(p,self.bounds);
}
- (void)updateTrackingAreas {
    [super updateTrackingAreas];
    if (_tracking) [self removeTrackingArea:_tracking];
    _tracking=[[NSTrackingArea alloc] initWithRect:NSZeroRect
        options:NSTrackingMouseEnteredAndExited|NSTrackingMouseMoved|NSTrackingActiveInKeyWindow|NSTrackingInVisibleRect
        owner:self userInfo:nil];
    [self addTrackingArea:_tracking];
}
- (instancetype)initWithFrame:(NSRect)frame {
    if ((self=[super initWithFrame:frame])) {
        self.layerContentsRedrawPolicy=NSViewLayerContentsRedrawOnSetNeedsDisplay;
        self.wantsLayer=YES;
        [self setupMetal];
    }
    return self;
}
- (BOOL)wantsUpdateLayer { return YES; }
- (BOOL)acceptPixels:(const uint8_t *)pixels width:(int32_t)w height:(int32_t)h stride:(int32_t)s {
    if (!pixels || !pf_frame_valid(w,h,s)) return NO;
    /* Core Animation may retain an older image while compositing. Give every
       submitted image immutable storage, independent of the borrowed ABI view. */
    CFDataRef data=CFDataCreate(NULL,pixels,(CFIndex)s*h);
    if (!data) return NO;
    CGDataProviderRef provider=CGDataProviderCreateWithCFData(data);
    CGColorSpaceRef color=CGColorSpaceCreateDeviceRGB();
    CGImageRef image=CGImageCreate(w,h,8,32,s,color,
        kCGBitmapByteOrder32Big|kCGImageAlphaLast,provider,NULL,false,kCGRenderingIntentDefault);
    CGDataProviderRelease(provider); CGColorSpaceRelease(color); CFRelease(data);
    if (!image) return NO;
    if (_image) CGImageRelease(_image);
    _image=image; _width=w; _height=h;
    if (_pipeline) {
        int next=(_current+1)%3;
        [_readers[next] waitUntilCompleted]; _readers[next]=nil;
        id<MTLTexture> texture=_textures[next];
        if (!texture || (int32_t)texture.width!=w || (int32_t)texture.height!=h) {
            MTLTextureDescriptor *d=[MTLTextureDescriptor texture2DDescriptorWithPixelFormat:MTLPixelFormatRGBA8Unorm
                width:(NSUInteger)w height:(NSUInteger)h mipmapped:NO];
            d.usage=MTLTextureUsageShaderRead;
            texture=_textures[next]=[_device newTextureWithDescriptor:d];
        }
        [texture replaceRegion:MTLRegionMake2D(0,0,(NSUInteger)w,(NSUInteger)h) mipmapLevel:0
            withBytes:pixels bytesPerRow:(NSUInteger)s];
        _current=next;
        if (_vrr && _frameLayer) [self drawCRT];
    }
    self.needsDisplay=YES; return YES;
}
- (void)placeFrame {
    if (!_image || !_frameLayer) return;
    double lw,lh; pf_logical_size(_width,_height,&lw,&lh);
    double scale=fmin(self.bounds.size.width/lw,self.bounds.size.height/lh);
    _frameLayer.frame=CGRectMake((self.bounds.size.width-lw*scale)/2,
        (self.bounds.size.height-lh*scale)/2,lw*scale,lh*scale);
    if (_crtLayer) _crtLayer.frame=_frameLayer.frame;
}
- (BOOL)crtActive { return (_crtProfile>0 || _vrr) && _pipeline && _textures[_current]; }
- (void)drawCRT {
    if (!_crtLayer) {
        _crtLayer=[CAMetalLayer layer];
        _crtLayer.device=_device;
        _crtLayer.pixelFormat=MTLPixelFormatBGRA8Unorm;
        _crtLayer.framebufferOnly=YES;
        _crtLayer.displaySyncEnabled=YES; /* present on vblank, never mid-scan */
        /* Hand the image to Core Animation in the same transaction as the plain
           layer would be. Presenting on its own would queue up to three frames
           whenever the game's 70 Hz outruns the display, adding input lag. */
        _crtLayer.presentsWithTransaction=!_vrr;
        CGColorSpaceRef color=CGColorSpaceCreateDeviceRGB();
        _crtLayer.colorspace=color; CGColorSpaceRelease(color);
        [self.layer addSublayer:_crtLayer];
        [self placeFrame];
    }
    double backing=self.window ? self.window.backingScaleFactor : 1;
    CGSize size=_crtLayer.bounds.size;
    CGSize pixels=CGSizeMake(fmax(1,round(size.width*backing)),fmax(1,round(size.height*backing)));
    _crtLayer.contentsScale=backing;
    if (!CGSizeEqualToSize(_crtLayer.drawableSize,pixels)) _crtLayer.drawableSize=pixels;
    id<CAMetalDrawable> drawable=[_crtLayer nextDrawable];
    if (!drawable) return;
    id<MTLTexture> texture=_textures[_current];
    MTLRenderPassDescriptor *pass=[MTLRenderPassDescriptor renderPassDescriptor];
    pass.colorAttachments[0].texture=drawable.texture;
    pass.colorAttachments[0].loadAction=MTLLoadActionDontCare;
    pass.colorAttachments[0].storeAction=MTLStoreActionStore;
    id<MTLCommandBuffer> commands=[_queue commandBuffer];
    id<MTLRenderCommandEncoder> encoder=[commands renderCommandEncoderWithDescriptor:pass];
    PFCRTParams params={{(float)texture.width,(float)texture.height},_crtProfile,
        pf_crt_strength((int)texture.height,pixels.height)};
    [encoder setRenderPipelineState:_pipeline];
    [encoder setFragmentTexture:texture atIndex:0];
    [encoder setFragmentBytes:&params length:sizeof params atIndex:0];
    [encoder drawPrimitives:MTLPrimitiveTypeTriangleStrip vertexStart:0 vertexCount:4];
    [encoder endEncoding];
    if (_vrr) {
        /* The display waits for the frame: no earlier than one tick after the
           last, so a variable-refresh screen runs at the game's own rate. */
        [commands presentDrawable:drawable afterMinimumDuration:1.0/70.086];
        [commands commit];
    } else {
        [commands commit];
        [commands waitUntilScheduled];
        [drawable present];
    }
    _readers[_current]=commands;
}
- (void)layout {
    [super layout];
    [CATransaction begin]; [CATransaction setDisableActions:YES];
    [self placeFrame];
    [CATransaction commit];
    if ([self crtActive]) [self drawCRT];
}
- (void)updateLayer {
    uint64_t start=mach_absolute_time();
    [CATransaction begin]; [CATransaction setDisableActions:YES];
    self.layer.backgroundColor=CGColorGetConstantColor(kCGColorBlack);
    if (!_frameLayer) {
        _frameLayer=[CALayer layer];
        _frameLayer.magnificationFilter=kCAFilterNearest;
        _frameLayer.minificationFilter=kCAFilterNearest;
        _frameLayer.contentsGravity=kCAGravityResize;
        [self.layer addSublayer:_frameLayer];
    }
    _frameLayer.contents=(__bridge id)_image;
    [self placeFrame];
    BOOL crt=[self crtActive];
    _frameLayer.hidden=crt;
    if (_crtLayer) _crtLayer.hidden=!crt;
    if (crt && !_vrr) [self drawCRT]; /* variable refresh draws on each new frame */
    [CATransaction commit];
    [self.host frameDrawnFrom:start];
}
- (void)keyDown:(NSEvent *)e { [self.host key:e down:YES]; }
- (void)keyUp:(NSEvent *)e { [self.host key:e down:NO]; }
- (void)flagsChanged:(NSEvent *)e { [self.host modifiers:e]; }
- (void)mouseMoved:(NSEvent *)e { [self.host motion:e]; }
- (void)mouseDragged:(NSEvent *)e { [self.host motion:e]; }
- (void)mouseDown:(NSEvent *)e { (void)e; [self.host button:YES]; }
- (void)mouseUp:(NSEvent *)e { (void)e; [self.host button:NO]; }
- (void)mouseEntered:(NSEvent *)e { (void)e; [self.host updateCursor]; }
- (void)mouseExited:(NSEvent *)e { (void)e; [self.host updateCursor]; }
- (void)dealloc { if (_image) CGImageRelease(_image); }
@end
