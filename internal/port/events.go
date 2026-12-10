package port

// runCellEvent runs table event AL (1-based, from an event cell) through
// the event list. An event fires once until another event fires: its
// record's +1 byte is set while it is the last one, and every other
// record of the list is cleared at the end.
//
// Record: +0 type, +1 fired, +4 award record, +6 hold interval,
// +8 hold steps, +0Ah/+0Ch ball speed, +0Eh/+10h ball position in pixels.
// Type 6 is a lock hole, type 5 holds the ball and pays its award in
// steps, other types set the frame's hit (type 14h also runs the
// award's trigger right away). Holes put the ball where the record says.
//
// The registers are kept as the original leaves them: its caller does
// not read them, but fire_award_trigger is still translated and gets
// what it got before.
func (b *Ball) runCellEvent() {
	c, v := b.c, &b.v
	b.wb(v.pendingEvent, 0xFF)
	n := uint16(c.AL()-1) * 2
	c.DX = n
	c.BX = b.rw(v.eventList) + n
	c.DX = b.rw(c.BX)
	if c.DX == 0 {
		// The original would clear a byte of the list and return through
		// a stack it never pushed; no table has an empty slot.
		panic("port: run_cell_event on an empty event slot")
	}
	rec := c.DX
	c.BX = rec
	c.BP = b.rw(rec + 4)
	c.AX = b.rw(c.BP + 2)
	if c.AH() != 0xFF {
		b.wb(v.effectRequest, c.AH())
	}
	if c.AL() != 0xFF {
		b.wb(v.musicRequest, c.AL())
	}
	switch {
	case b.rb(rec+1) != 0:
		b.wb(rec+1, 0)
	case b.rb(rec) == 6:
		b.wb(rec+1, 0xFF)
		b.wb(v.holeReleasing, 0xFF)
		if b.lockHole(rec) {
			b.holdBall(rec)
		}
		b.placeBall(rec)
	case b.rb(rec) == 5:
		c.AX = b.rw(rec + 8)
		b.ww(v.holdSteps, c.AX)
		c.AX = b.rw(rec + 6)
		b.ww(v.holdInterval, c.AX)
		b.ww(v.holdCountdown, 1)
		b.holdBall(rec)
		b.placeBall(rec)
	default:
		b.ww(v.hitRecord, rec)
		c.SI = b.rw(rec + 4)
		if b.rb(rec) == 0x14 && c.SI != 0 {
			si := c.SI
			b.call("fire_award_trigger")
			c.SI = si
		}
		b.ww(v.hitAward, c.SI)
	}
	c.DX = rec
	for c.BX = b.rw(v.eventList); ; c.BX += 2 {
		c.SI = b.rw(c.BX)
		if c.SI == 0xFFFF {
			break
		}
		if c.SI != rec {
			b.wb(c.SI+1, 0)
		}
	}
	c.ZF = true
}

// lockHole handles a lock hole once the locks are lit: an empty lock of
// this hole locks the ball (its light loses bits 2 and 4). It reports
// whether the ball is held; a hole that is already locked lets it go.
func (b *Ball) lockHole(rec uint16) bool {
	c, v := b.c, &b.v
	if b.rb(v.locksArmed) == 0 {
		return true
	}
	for c.DI = b.rw(v.lockHoles); int16(b.rw(c.DI)) >= 0; c.DI += 6 {
		if b.rw(c.DI) != rec {
			continue
		}
		state := b.rw(c.DI + 4)
		if state == 0 {
			b.wb(v.holeReleasing, 0xFF)
		}
		if int16(state) < 0 {
			return false
		}
		b.ww(c.DI+4, 0xFFFF)
		b.wb(v.lockChanged, 0xFF)
		if light := b.rw(c.DI + 2); light != 0 {
			c.BP = light
			b.wb(light, b.rb(light)&0xEB)
		}
		return true
	}
	return true
}

// holdBall keeps the ball in the hole of record rec and starts its award.
func (b *Ball) holdBall(rec uint16) {
	c, v := b.c, &b.v
	b.wb(v.ballHeld, 0xFF)
	b.ww(v.multiballInterval, 0)
	b.ww(v.hitRecord, rec)
	c.SI = b.rw(rec + 4)
	b.ww(v.holdRecord, c.SI)
	c.AX = b.rw(v.queueEnd)
	b.ww(v.queueStart, c.AX)
	if c.SI != 0 {
		b.call("fire_award_trigger")
	}
	c.BX = rec
}

// placeBall sets the ball's speed and position from hole record rec.
func (b *Ball) placeBall(rec uint16) {
	c, v := b.c, &b.v
	b.ww(v.ballDX, b.rw(rec+0x0A))
	c.AX = b.rw(rec + 0x0C)
	b.ww(v.ballDY, c.AX)
	b.ww(v.ballX+1, b.rw(rec+0x0E)<<2)
	c.AX = b.rw(rec+0x10) << 2
	b.ww(v.ballY+1, c.AX)
	c.CF = false
}
