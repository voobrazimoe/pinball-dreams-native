package physics

// ball_probe tests the pixel next to the ball (BX x, DX y) in one
// direction. AL holds the step code: bit 0 the axis (0 x, 1 y), bit 1 set
// to step against the ball's direction. CL collects the directions that
// are already blocked in this substep, as a mask: 1 x-, 2 x+, 4 y-, 8 y+
// (as the ball moves; see sideMask).
//
// Results, as the walk in ball_substep reads them:
//   - blocked before: CF and not ZF, position unchanged;
//   - hit: CF and ZF, position unchanged, surface_angle and cell_kind
//     describe the surface, the direction is added to CL;
//   - free: no CF, BX and DX are the new pixel.

// sideMask is the bit for a step: the sign of the step on its axis.
func sideMask(code, dir uint8) uint8 {
	forward := code&2 == 0
	up := int8(dir) < 0 // moving toward smaller x or y
	m := uint8(2)
	if up == forward {
		m = 1
	}
	if code&1 != 0 {
		m <<= 2
	}
	return m
}

// shapeHit tests the pixel (x, y) against one flipper frame shape at p:
// x0, y0 (words), width, kind (bytes), height (word), then for kinds
// without bit 7 a cumulative count per row, the x positions of the edge
// pixels of each row and their angles.
func (b *Ball) shapeHit(p, x, y uint16) (kind, angle uint8, hit bool) {
	xo := x - b.rw(p)
	yo := y - b.rw(p+2)
	if xo>>8 != 0 || int16(yo) < 0 || uint8(xo) > b.rb(p+4) || yo >= b.rw(p+6) {
		return 0, 0, false
	}
	kind = b.rb(p + 5)
	b.wb(b.v.cellKind, kind) // even if the rows below miss
	if kind&0x80 != 0 {      // a solid box: straight up or down
		return kind & 0x3F, kind&0x40<<1 | 0x40, true
	}
	rows := p + 6
	h := b.rw(rows)
	base := rows + 1 + 2*h
	start := uint16(0)
	if yo != 0 {
		start = b.rw(rows + 2*yo)
	}
	n := b.rw(rows+2*yo+2) - start - 1
	if n>>8 != 0 {
		return 0, 0, false
	}
	count := int(uint8(n)) + 1
	list := base + 1 + start
	for i := 0; i < count; i++ {
		if b.rb(list+uint16(i)) == uint8(xo) {
			total := b.rw(base - 1)
			return 0, b.rb(list + uint16(i) + total), true
		}
	}
	return 0, 0, false
}

func (b *Ball) ballProbe() {
	v := &b.v
	c := b.c
	x0, y0 := c.BX, c.DX
	code := c.AL()
	flags := c.CL()
	b.wb(v.rotSin, 0) // counts the flipper shapes missed
	x, y := x0, y0
	var mask uint8
	if code&1 == 0 {
		dir := b.rb(v.dirX)
		step := uint16(int16(int8(dir)))
		if code&2 == 0 {
			x += step
		} else {
			x -= step
		}
		mask = sideMask(code, dir)
	} else {
		dir := b.rb(v.dirY)
		step := uint16(int16(int8(dir)))
		if code&2 == 0 {
			y += step
		} else {
			y -= step
		}
		mask = sideMask(code, dir)
	}
	b.wb(v.surfaceAngle, mask)
	cx := uint16(code)<<8 | uint16(flags)
	c.SF, c.OF = false, false
	if mask&flags != 0 {
		c.AX, c.BX, c.DX, c.CX = uint16(code), x0, y0, cx
		c.CF, c.ZF = true, false
		return
	}
	c.SI = cx
	b.ww(v.rotCos, x)
	b.ww(v.probeY, y)

	hit := func(angle uint8) {
		b.wb(v.surfaceAngle, angle)
		c.AX, c.BX, c.DX, c.CX = uint16(code), x0, y0, uint16(code)<<8|uint16(flags|mask)
		c.CF, c.ZF = true, true
	}
	free := func() {
		c.AX, c.BX, c.DX, c.CX = uint16(code), x, y, cx
		c.CF, c.ZF = false, code == 0
	}

	// the flippers, the right one mirrored
	for side := uint8(1); side <= 2; side++ {
		frame := b.rb(v.leftDrawn)
		fx := x
		if side == 2 {
			frame = b.rb(v.rightDrawn)
			if x > b.rw(v.mirrorWidth) {
				break
			}
			fx = b.rw(v.mirrorWidth) - x
		}
		shape := b.rw(v.flipperShapes + 2*uint16(frame))
		kind, angle, ok := b.shapeHit(shape, fx, y)
		if !ok {
			b.wb(v.rotSin, b.rb(v.rotSin)+1)
			continue
		}
		if b.rb(shape+5)&0x80 != 0 {
			b.wb(v.cellKind, kind)
		} else {
			b.wb(v.cellKind, side)
			if side == 2 {
				angle = -angle
			}
		}
		hit(angle)
		return
	}

	// the collision layer
	if y>>8 >= 2 {
		b.wb(v.cellArm, 0xFF)
		free()
		return
	}
	cl, ok := b.lookup(y, uint8(x), x&0x100 != 0)
	if !ok {
		b.wb(v.cellArm, 0xFF)
		free()
		return
	}
	b.wb(v.cellKind, cl.kind)
	if cl.kind&0xF == 0xF {
		c.AX = uint16(cl.kind)
		c.DX = uint16(cl.angle) << 8
		bx := c.BX
		b.call("special_cell")
		c.BX = bx
		if !c.CF {
			free()
			return
		}
	}
	hit(cl.angle)
}
