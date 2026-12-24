package dos

// mouse answers int 33h: no mouse for now, so the menu is driven by keys.
// Mouse is the int 33h mouse: when Present, the program sees a two-button
// mouse at X, Y (clamped to the range it sets) with Buttons down.
type Mouse struct {
	Present bool
	X, Y    int
	Buttons uint16
	// Shown is the driver's cursor counter: the driver draws its own
	// pointer while it is 0 (int 33h AX=1 raises it, AX=2 lowers it)
	Shown      int
	minX, maxX int
	minY, maxY int
}

// SetRange is what a mouse driver does when the video mode changes: the
// pointer's range becomes the new screen's.
func (o *Mouse) SetRange(maxX, maxY int) {
	o.minX, o.maxX, o.minY, o.maxY = 0, maxX, 0, maxY
	o.Move(0, 0)
}

// Move moves the pointer by dx, dy within the program's range.
func (o *Mouse) Move(dx, dy int) {
	o.X = max(o.minX, min(o.maxX, o.X+dx))
	o.Y = max(o.minY, min(o.maxY, o.Y+dy))
}

func (m *Machine) mouse() {
	c, o := m.C, &m.Mouse
	switch c.AX {
	case 0:
		if !o.Present {
			c.AX, c.BX = 0, 0
			return
		}
		// the range is the screen's, as a driver sets it for the mode
		maxY := 199
		if m.VGA.Mode12 || m.VGA.SVGA {
			maxY = 479
		}
		*o = Mouse{Present: true, Buttons: o.Buttons, Shown: -1, maxX: 639, maxY: maxY}
		o.X, o.Y = 320, (maxY+1)/2
		c.AX, c.BX = 0xFFFF, 2
	case 1:
		o.Shown = min(o.Shown+1, 0)
	case 2:
		o.Shown--
	case 3:
		c.BX, c.CX, c.DX = o.Buttons, uint16(o.X), uint16(o.Y)
	case 4:
		o.X, o.Y = int(int16(c.CX)), int(int16(c.DX))
		o.Move(0, 0)
	case 7:
		o.minX, o.maxX = int(int16(c.CX)), int(int16(c.DX))
		o.Move(0, 0)
	case 8:
		o.minY, o.maxY = int(int16(c.CX)), int(int16(c.DX))
		o.Move(0, 0)
	}
}

// Range is where the program lets the pointer go.
func (o *Mouse) Range() (minX, maxX, minY, maxY int) { return o.minX, o.maxX, o.minY, o.maxY }
