package vga

import (
	"image"
	"math/rand"
	"testing"
)

// Render against the plain definition: a pixel is the DAC colour of the
// byte that plane x&3 holds at the line's address plus x/4.
func TestRenderMatchesDefinition(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	v := New()
	for p := range v.Planes {
		r.Read(v.Planes[p][:])
	}
	for i := range v.DAC {
		v.DAC[i] = [3]uint8{uint8(r.Intn(64)), uint8(r.Intn(64)), uint8(r.Intn(64))}
	}
	check := func(what string, img *image.RGBA, x, y, addr int) {
		c := v.DAC[v.Planes[x&3][uint16(addr+x>>2)]]
		got := img.Pix[img.PixOffset(x, y):][:4]
		for i, want := range c {
			if got[i] != want<<2|want>>4 {
				t.Fatalf("%s: pixel %d,%d is %v, want DAC %v", what, x, y, got, c)
			}
		}
		if got[3] != 0xFF {
			t.Fatalf("%s: pixel %d,%d has alpha %d", what, x, y, got[3])
		}
	}
	// The start wraps at 64 KB; the split screen starts over at address 0,
	// also in the middle of a doubled line.
	for _, start := range []int{0, 1920, 0xFF00} {
		for _, compare := range []int{0x3FF, 351, 352, 0} {
			for _, scan := range []uint8{0, 1} {
				v.CRTC[0x0C], v.CRTC[0x0D] = uint8(start>>8), uint8(start)
				v.CRTC[0x18] = uint8(compare)
				v.CRTC[7] = v.CRTC[7]&^0x10 | uint8(compare>>8&1)<<4
				v.CRTC[9] = scan | uint8(compare>>9&1)<<6
				img := image.NewRGBA(image.Rect(0, 0, 320, v.Scanlines()))
				v.Render(img)
				addr := start
				for y := range v.Scanlines() {
					if y == compare+1 || y == 0 && compare == 0 {
						addr = 0
					}
					for x := range 320 {
						check("Render", img, x, y, addr)
					}
					if (y+1)%int(scan+1) == 0 {
						addr += 80
					}
				}
			}
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, 320, 30))
	v.RenderRows(img, 5, 0xFFC0, 20)
	for y := range 20 {
		for x := range 320 {
			check("RenderRows", img, x, y+5, 0xFFC0+80*y)
		}
	}
}
