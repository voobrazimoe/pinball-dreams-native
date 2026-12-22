package engine

import "image"

// render draws the frame with one row per line of video memory: the
// tables' 200 lines doubled to 400 scanlines come out as 320x200, the
// menu's 400 real lines as 320x400, the high resolution option as 320x350,
// the history pages (VESA mode 101h) as 640x480.
func (e *Engine) render() {
	v := e.m.VGA
	n := v.Scanlines()
	if n <= 0 || n > 600 {
		return
	}
	w := v.Width()
	if e.scan == nil || e.scan.Rect.Dy() != n || e.scan.Rect.Dx() != w {
		e.scan = image.NewRGBA(image.Rect(0, 0, w, n))
	}
	v.Render(e.scan)
	if m := &e.m.Mouse; m.Present && m.Shown >= 0 && w == 640 {
		drawPointer(e.scan, m.X, m.Y)
	}
	r := max(v.Repeat(), 1)
	if r == 1 {
		e.img = e.scan
		return
	}
	if e.img == nil || e.img == e.scan || e.img.Rect.Dy() != n/r || e.img.Rect.Dx() != w {
		e.img = image.NewRGBA(image.Rect(0, 0, w, n/r))
	}
	for y := 0; y < n/r; y++ {
		copy(e.img.Pix[y*e.img.Stride:(y+1)*e.img.Stride], e.scan.Pix[y*r*e.scan.Stride:])
	}
}

// Frame is the last rendered frame; it is reused by the next Advance.
func (e *Engine) Frame() *image.RGBA { return e.img }

// pointer is the mouse driver's own cursor, drawn over the 640-pixel
// screens (the history lists show it with int 33h AX=1): '#' white,
// '.' black.
var pointer = []string{
	".",
	"..",
	".#.",
	".##.",
	".###.",
	".####.",
	".#####.",
	".######.",
	".#######.",
	".####....",
	".#..#.",
	"..  .#.",
	"     .#.",
	"      ..",
}

func drawPointer(img *image.RGBA, px, py int) {
	for dy, row := range pointer {
		for dx, ch := range row {
			x, y := px+dx, py+dy
			if ch == ' ' || !(image.Point{x, y}.In(img.Rect)) {
				continue
			}
			v := uint8(0)
			if ch == '#' {
				v = 0xFF
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = v, v, v, 0xFF
		}
	}
}
