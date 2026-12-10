package physics

// framePixel tests the ball pixel (x, y) against the flipper frame shape at
// p (layout in shapeHit). A pixel between the first and last edge pixel of
// its row is inside the blade; the result is the angle of the nearest edge
// pixel of that row. base is where the row lists start.
func (b *Ball) framePixel(p, x, y uint16) (angle uint8, base uint16, hit bool) {
	xo := x - b.rw(p)
	yo := y - b.rw(p+2)
	if xo>>8 != 0 || int16(yo) < 0 || uint8(xo) > b.rb(p+4) || yo >= b.rw(p+6) {
		return 0, 0, false
	}
	rows := p + 6
	h := b.rw(rows)
	base = rows + 1 + 2*h
	start := uint16(0)
	if yo != 0 {
		start = b.rw(rows + 2*yo)
	}
	n := b.rw(rows+2*yo+2) - start - 1
	if n>>8 != 0 {
		return 0, 0, false
	}
	list := base + 1 + start
	last := list + n
	if uint8(xo) < b.rb(list) || b.rb(last) < uint8(xo) {
		return 0, 0, false
	}
	best, dist := uint16(0), uint8(0xFF)
	for i := uint16(0); i <= n&0xFF; i++ {
		d := b.rb(list+i) - uint8(xo)
		if int(b.rb(list+i)) < int(uint8(xo)) {
			d = -d
		}
		if d < dist {
			best, dist = i, d
		}
	}
	return b.rb(list + best + b.rw(base-1)), base, true
}

// flipperSweep moves a flipper's collision frame (record at BX: target
// frame, drawn frame) one frame at a time toward its target, and pushes
// the ball pixel (CX, DX) out of every frame it passes through, one pixel
// at a time along the edge's angle. rot_cos is the hit flag (byte 1 on a
// hit, its second byte the last edge angle). CX and DX come back pushed
// out.
func (b *Ball) flipperSweep() {
	v := &b.v
	c := b.c
	rec := c.BX
	x, y := c.CX, c.DX
	b.ww(v.rotCos, 0)
	for {
		target, drawn := b.rb(rec), b.rb(rec+1)
		if drawn == target {
			break
		}
		if target < drawn {
			drawn--
		} else {
			drawn++
		}
		b.wb(rec+1, drawn)
		shape := b.rw(v.flipperShapes + 2*uint16(drawn))
		for {
			angle, base, hit := b.framePixel(shape, x, y)
			if !hit {
				break
			}
			c.DI = base - 1
			b.wb(v.rotCos+1, angle)
			a := angle - 0x20
			step := uint16(0xFFFF)
			if a&0x80 != 0 {
				step = 1
			}
			if a&0x40 == 0 {
				x += step
			} else {
				y += step
			}
			b.wb(v.rotCos, 1)
		}
	}
	c.BX, c.CX, c.DX = rec, x, y
	c.AX = uint16(b.rb(rec))
}
