package physics

// ballSubstep moves the ball for one of the three substeps of a frame:
// both flippers sweep to their new frames (and may hit the ball), then the
// ball walks pixel by pixel, Bresenham-style, along its speed. Every step
// is probed; a hit is bounced (hit_dispatch), a blocked direction makes
// the ball slide along the other axis or stop on it. Finally the sub-pixel
// position follows the speed, the pixel position comes from the walk, and
// flippers_and_gravity runs.
func (b *Ball) ballSubstep() {
	v := &b.v
	c := b.c
	if b.rb(v.ballHeld) != 0 {
		c.CF, c.ZF = false, false
		return
	}
	b.ww(v.hitAward, 0)
	b.wb(v.kickerHit, 0)
	b.ww(v.hitRecord, 0)
	b.stepDeltas()
	total := c.CH()
	cl := c.CL()
	ax := c.AX
	x := uint16(int16(b.rw(v.ballX+1)) >> 2)
	y := uint16(int16(b.rw(v.ballY+1)) >> 2)

	dispatch := func(ch, cl uint8) {
		c.BX, c.DX = x, y
		c.CX = uint16(ch)<<8 | uint16(cl)
		b.call("hit_dispatch")
	}

	// the flippers
	c.CX, c.DX, c.BX = x, y, v.leftFrame
	b.flipperSweep()
	flipperHit := false
	hitWord := b.rw(v.rotCos)
	if uint8(hitWord) != 0 {
		flipperHit = true
		hitWord = hitWord&0xFF00 | 1
	} else if c.CX > b.rw(v.mirrorWidth) {
		b.wb(v.rightFrame+1, b.rb(v.rightFrame))
	} else {
		c.CX = b.rw(v.mirrorWidth) - c.CX
		c.BX = v.rightFrame
		b.flipperSweep()
		c.CX = b.rw(v.mirrorWidth) - c.CX
		hitWord = b.rw(v.rotCos)
		if uint8(hitWord) != 0 {
			flipperHit = true
			hitWord = uint16(-uint8(hitWord>>8))<<8 | 2
		}
	}
	x, y = c.CX, c.DX
	c.AX = ax&0xFF00 | uint16(total)
	c.CX = uint16(total)<<8 | uint16(cl)
	if flipperHit {
		b.Paths["flipper"]++
		b.ww(v.cellKind, hitWord)
		b.wb(v.rotSin, 0)
		b.wb(v.stepsLeft, total)
		dispatch(1, 0)
		if b.rb(v.stepsLeft) != 0 {
			b.walkFrom(x, y)
		} else {
			c.BX, c.DX = x, y
		}
	} else if total != 0 {
		b.wb(v.stepsLeft, total)
		c.CX &= 0xFF00
		b.walkFrom(x, y)
	} else {
		b.c.BX, b.c.DX = x, y
	}
	b.finishSubstep()
}

// probe runs ball_probe for the step code from the pixel in BX, DX with
// the blocked-direction mask cl; it reports CF.
func (b *Ball) probe(code, cl uint8) bool {
	c := b.c
	c.AX = c.AX&0xFF00 | uint16(code)
	c.CX = c.CX&0xFF00 | uint16(cl)
	b.ballProbe()
	return c.CF
}

// walkFrom walks the pixels left in steps_left from (x, y). walk_balance
// picks the axis of each step so that the steps follow the speed's slope.
// A surface is bounced off. A step into a direction already blocked in
// this substep tries the other axis first; when the ball can move neither
// way, it stops on one axis and keeps only the other axis's steps.
func (b *Ball) walkFrom(x, y uint16) {
	v := &b.v
	c := b.c
	c.BX, c.DX = x, y
	for {
		w := b.rb(v.walk)
		dx := w + b.rb(v.stepX)
		if int8(dx) < 0 {
			dx = -dx
		}
		dy := w - b.rb(v.stepY)
		if int8(dy) < 0 {
			dy = -dy
		}
		code := uint8(1)
		if dy < dx {
			code = 0
		}
		if !b.probe(code, c.CL()&0x7F) {
			b.freeStep(c.AL())
		} else if ox, oy := c.BX, c.DX; c.ZF {
			b.Paths["bounce"]++
			c.CX = uint16(c.AL())<<8 | c.CX&0xFF
			b.call("hit_dispatch")
			c.BX, c.DX = ox, oy
			if b.rb(v.stepsLeft) == 0 {
				return
			}
			continue
		} else if code, moved := b.unblock(code, ox, oy); moved {
			b.Paths["slide"]++
			b.slideStep(code)
		} else {
			b.Paths["stop"]++
			b.stopAxis(code, ox, oy)
			if b.rb(v.stepsLeft) == 0 {
				return
			}
			continue
		}
		if b.rb(v.stepsLeft) == 0 {
			return
		}
	}
}

// tryPair probes code from the current pixel, and from there the step
// code^flip that was blocked, without the blocked mask. It returns the
// code of the last probe and whether the ball got through both.
func (b *Ball) tryPair(code, flip uint8) (uint8, bool) {
	c := b.c
	if b.probe(code, c.CL()) {
		return c.AL(), false
	}
	saved := c.CX
	if !b.probe(c.AL()^flip, 0) {
		return c.AL(), true
	}
	c.CX = saved
	return c.AL() ^ flip, false
}

// unblock handles a step whose direction is already blocked: it tries the
// other axis and then the blocked step from there, then the other axis the
// opposite way. It returns the code to slide with and true, or the code to
// stop with and false.
func (b *Ball) unblock(code uint8, ox, oy uint16) (uint8, bool) {
	v := &b.v
	c := b.c
	got, ok := b.tryPair(code^1, 1)
	if ok {
		return got, true
	}
	a := got ^ 6
	step := b.rb(v.stepX)
	if a&1 != 0 {
		step = b.rb(v.stepY)
	}
	if step != 0 {
		return a, false
	}
	c.BX, c.DX = ox, oy
	got, ok = b.tryPair(a, 3)
	if ok {
		return got, true
	}
	return a, false
}

// slideStep moves the balance for a step that got around a blocked one.
func (b *Ball) slideStep(code uint8) {
	v := &b.v
	// the original tests the code shifted right by one: its bit 2, turned
	// over for a y step
	p := v.stepX
	back := code>>2&1 != 0
	if code&1 != 0 {
		p = v.stepY
		back = !back
	}
	w := b.rb(v.walk)
	if back {
		w -= b.rb(p)
	} else {
		w += b.rb(p)
	}
	b.wb(v.walk, w)
	b.freeStep(b.c.AL())
}

// freeStep moves the balance for a step on the axis of code and counts
// it.
func (b *Ball) freeStep(code uint8) {
	v := &b.v
	c := b.c
	c.CX = uint16(code)<<8 | c.CX&0xFF
	if code&1 != 0 {
		b.wb(v.walk, b.rb(v.walk)+b.rb(v.stepX))
	} else {
		b.wb(v.walk, b.rb(v.walk)-b.rb(v.stepY))
	}
	if c.CL()&0x80 != 0 { // an object hit while passing (not reached in PD/PD2)
		y := c.DX
		c.BX = v.stepY
		if code&1 != 0 {
			c.BX = v.stepX
		}
		b.call("hit_dispatch")
		c.DX = y
	}
	c.CX &= 0xFF00
	b.wb(v.stepsLeft, b.rb(v.stepsLeft)-1)
}

// stopAxis stops the ball on the axis of code at (ox, oy): that axis's
// steps are dropped and the balance restarts.
func (b *Ball) stopAxis(code uint8, ox, oy uint16) {
	v := &b.v
	c := b.c
	c.BX, c.DX = ox, oy
	b.wb(v.walk, 0)
	keep := b.rb(v.stepX)
	if code&1 == 0 {
		b.wb(v.stepY, 0)
	} else {
		b.wb(v.stepX, 0)
		keep = b.rb(v.stepY)
	}
	if b.rb(v.stepsLeft) >= keep {
		b.wb(v.stepsLeft, keep)
	}
}

// finishSubstep adds the speed to the sub-pixel position, takes the pixel
// position from the walk (BX, DX) and runs flippers_and_gravity.
func (b *Ball) finishSubstep() {
	v := &b.v
	c := b.c
	for _, a := range []struct{ pos, speed, pixel uint16 }{
		{v.ballX, v.ballDX, c.BX}, {v.ballY, v.ballDY, c.DX},
	} {
		b.ww(a.pos, b.rw(a.pos)+b.rw(a.speed))
		b.ww(a.pos+1, a.pixel<<2|uint16(b.rb(a.pos+1)&3))
	}
	b.flippersAndGravity()
}
