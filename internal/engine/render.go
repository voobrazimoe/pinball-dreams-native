package engine

import (
	"image"

	"pinballdreams/internal/options"
)

// render draws the frame with one row per line of video memory: the
// tables' 200 lines doubled to 400 scanlines come out as 320x200, the
// menu's 400 real lines as 320x400, the high resolution option as 320x350,
// the history pages (VESA mode 101h) as 640x480.
func (e *Engine) render() {
	v := e.m.VGA
	if e.renderTable() {
		return
	}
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
	if e.img == nil || e.img == e.scan || e.img == e.full || e.img.Rect.Dy() != n/r || e.img.Rect.Dx() != w {
		e.img = image.NewRGBA(image.Rect(0, 0, w, n/r))
	}
	for y := 0; y < n/r; y++ {
		copy(e.img.Pix[y*e.img.Stride:(y+1)*e.img.Stride], e.scan.Pix[y*r*e.scan.Stride:])
	}
}

const (
	tableRows  = 512
	panelRows  = 24             // the score panel, at the start of video memory
	tableStart = panelRows * 80 // the table follows it
)

// SetFullTable draws whole tables, 320x536 with the panel on top, instead
// of the 200 or 350 lines the VGA shows. The game does not notice.
func (e *Engine) SetFullTable(on bool) {
	if e.fullTable != on {
		e.fullTable = on
		if !e.ended {
			e.render()
		}
	}
}

// AtTable tells whether a table is on the screen: not a selector, a clip or
// an opening.
func (e *Engine) AtTable() bool {
	v := e.m.VGA
	return e.m != e.menu && !e.clip && !e.intro && !v.SVGA && !v.Mode12 && e.m.Prog.Vars["nudge_phase"] != 0
}

func (c *Core) showView() { c.e.SetFullTable(c.wholeTable || c.tallHost) }

// cycleView is the V key: the whole table or the original's scrolled part
// of it, saved in settings.ini.
func (c *Core) cycleView() {
	text := "SCROLLING"
	if !c.wholeTable {
		text = "FULL TABLE"
	}
	if err := c.setView(!c.wholeTable); err != nil {
		text = "COULD NOT SAVE"
	}
	c.notice.Show(text, c.now)
}

func (c *Core) setView(whole bool) error {
	c.wholeTable = whole
	c.showView()
	if c.state == "" {
		return nil
	}
	return options.SaveView(c.state, whole)
}

// renderTable draws the whole table when it is asked for and one runs.
func (e *Engine) renderTable() bool {
	v := e.m.VGA
	if !e.fullTable || !e.AtTable() {
		return false
	}
	const rows = panelRows + tableRows
	if e.full == nil {
		e.full = image.NewRGBA(image.Rect(0, 0, 320, rows))
	}
	// a nudge shakes the table by a row, as the original's scroll does
	shift := 0
	switch e.m.DataByte("nudge_phase") {
	case 1:
		shift = 1
	case 2:
		shift = -1
	}
	v.RenderRows(e.full, 0, 0, panelRows)
	from := max(0, shift)
	v.RenderRows(e.full, panelRows+from-shift, tableStart+80*from, tableRows-max(shift, -shift))
	e.img = e.full
	return true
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
