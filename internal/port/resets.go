package port

// Resets at the start of a ball and of a game. The per-ball lists hold
// mode and trigger records; the routines for a ball skip the records
// whose state (+1) is set, the ones for a game reset them all.

// lightGroupsClearForced switches every light of the light groups off
// for the current player (except lights with flag 80h) and stops their
// flashing.
func (b *Ball) lightGroupsClearForced() {
	c, v := b.c, &b.v
	for c.BX = b.rw(v.lightGroups); ; {
		c.AX = b.rw(c.BX)
		c.BX += 2
		if int16(c.AX) < 0 {
			return
		}
		for c.SI = b.rw(c.AX); ; c.SI = b.rw(c.SI + 6) {
			b.wb(c.SI, b.rb(c.SI)&0xFD)
			if b.rb(c.SI)&0x80 == 0 {
				c.SetAL(^b.rb(v.playerBit))
				b.wb(c.SI+1, b.rb(c.SI+1)&c.AL())
			}
			if b.rw(c.SI+6) == 0 {
				break
			}
		}
	}
}

// resetModesForBall stops the per-ball modes (type 1Fh modes stay on),
// clears their timers, then resets the per-ball triggers.
func (b *Ball) resetModesForBall() {
	c, v := b.c, &b.v
	for c.BX = b.rw(v.modesPerBall); ; {
		c.AX = b.rw(c.BX)
		c.BX += 2
		if int16(c.AX) < 0 {
			break
		}
		c.SI = c.AX
		if b.rb(c.SI+1) == 0 {
			b.wb(c.SI+0x22, 0)
		}
		if b.rb(c.SI) == 0x1F {
			b.wb(c.SI+0x22, 0xFF)
		}
		if b.rb(c.SI+0x23)&6 != 0 {
			b.ww(c.SI+0x26, 0)
		}
	}
	b.resetTriggersForBall()
}

// resetTriggersForBall puts the step counters of the per-ball step
// triggers back to 0.
func (b *Ball) resetTriggersForBall() {
	c, v := b.c, &b.v
	for c.BX = b.rw(v.triggersPerBall); ; {
		c.AX = b.rw(c.BX)
		c.BX += 2
		if int16(c.AX) < 0 {
			return
		}
		c.SI = c.AX
		if b.rb(c.SI+1) == 0 && b.rb(c.SI) != 0x2A {
			for i := uint16(2); i <= 8; i += 2 {
				b.ww(c.SI+i, 0)
			}
		}
	}
}

// resetModesForGame and resetTriggersForGame do the same for every
// record.
func (b *Ball) resetModesForGame() {
	c, v := b.c, &b.v
	for c.SI = b.rw(v.modesPerBall); ; {
		c.CX = b.rw(c.SI)
		c.SI += 2
		if int16(c.CX) < 0 {
			break
		}
		c.DI = c.CX
		b.wb(c.DI+0x22, 0)
		if b.rb(c.DI) == 0x1F {
			b.wb(c.DI+0x22, 0xFF)
		}
		c.SetDL(b.rb(c.DI+0x23) & 6)
		if c.DL() != 0 {
			b.ww(c.DI+0x26, 0)
		}
	}
	b.resetTriggersForGame()
}

func (b *Ball) resetTriggersForGame() {
	c, v := b.c, &b.v
	for c.SI = b.rw(v.triggersPerBall); ; {
		c.DX = b.rw(c.SI)
		c.SI += 2
		if int16(c.DX) < 0 {
			return
		}
		c.DI = c.DX
		if b.rb(c.DI) != 0x2A {
			for i := uint16(2); i <= 8; i += 2 {
				b.ww(c.DI+i, 0)
			}
		}
	}
}
