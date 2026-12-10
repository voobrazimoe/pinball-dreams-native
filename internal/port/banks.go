package port

// Target banks are the chains of targets behind each target rectangle
// (+8: the bank's award record, whose +0 is the first target; targets
// chain through +4). Light groups are chains of lights (+6).

// checkTargetBanks pays the first bank whose targets are all lit for the
// current player, and starts switching them off one by one 28h frames
// later (target_bank_reset).
func (b *Ball) checkTargetBanks() {
	c, v := b.c, &b.v
	if b.rw(v.bankDelay) != 0 {
		return
	}
	c.DX = uint16(b.rb(v.playerBit))<<8 | c.DX&0xFF
	for c.SI = b.rw(v.rects[2]); b.rw(c.SI) != 0xFFFF; c.SI += 0x0A {
		for c.DI = b.rw(b.rw(c.SI + 8)); ; c.DI = c.AX {
			c.DX = c.DX&0xFF00 | uint16(b.rb(c.DI+1)&c.DH())
			if c.DL() == 0 {
				break
			}
			c.AX = b.rw(c.DI + 4)
			if c.AX == 0 {
				b.ww(v.bankDelay, 0x28)
				c.SI = b.rw(c.SI + 8)
				c.BX = b.rw(c.SI)
				b.ww(v.bankNext, c.BX)
				b.call("fire_award_trigger")
				return
			}
		}
	}
}

// checkLightGroups pays the first light group whose lights are all lit
// for the current player (a light with bit 3 set keeps its group from
// counting), switches the group off and flashes it for 46h frames.
func (b *Ball) checkLightGroups() {
	c, v := b.c, &b.v
	if b.rw(v.groupFlashTimer) != 0 {
		return
	}
	c.SI = b.rw(v.lightGroups)
	bit := b.rb(v.playerBit)
	c.DX = c.DX&0xFF00 | uint16(bit)
	for {
		c.AX = b.rw(c.SI)
		c.SI += 2
		if int16(c.AX) < 0 {
			return
		}
		if b.groupLit(bit) {
			break
		}
	}
	c.SI = c.AX
	b.ww(v.groupFlashTimer, 0x46)
	b.ww(v.groupFlash, c.SI)
	c.DX = c.DX&0xFF00 | uint16(^bit)
	for c.BX = b.rw(c.SI); ; {
		c.DI = c.BX
		b.wb(c.DI+1, b.rb(c.DI+1)&c.DL())
		b.wb(c.DI, b.rb(c.DI)&0xFD)
		c.BX = b.rw(c.DI + 6)
		if c.BX == 0 {
			break
		}
	}
	b.call("fire_award_trigger")
}

// groupLit walks the light chain of group AX and reports whether every
// light of it is lit for the player.
func (b *Ball) groupLit(bit uint8) bool {
	c := b.c
	for c.DI = b.rw(c.AX); ; c.DI = c.BX {
		c.CX = c.CX&0xFF00 | uint16(b.rb(c.DI))
		if c.CL()&8 != 0 {
			return false
		}
		c.CX = c.CX&0xFF00 | uint16(b.rb(c.DI+1)&bit)
		if c.CL() == 0 {
			return false
		}
		c.BX = b.rw(c.DI + 6)
		if c.BX == 0 {
			return true
		}
	}
}

// targetBankReset switches the targets of a paid bank off for the
// current player, one per frame after the first delay.
func (b *Ball) targetBankReset() {
	c, v := b.c, &b.v
	if b.rw(v.bankNext) == 0 {
		return
	}
	d := b.rw(v.bankDelay) - 1
	b.ww(v.bankDelay, d)
	if d != 0 {
		return
	}
	c.SI = b.rw(v.bankNext)
	c.DX = c.DX&0xFF00 | uint16(^b.rb(v.playerBit))
	b.wb(c.SI+1, b.rb(c.SI+1)&c.DL())
	c.AX = b.rw(c.SI + 4)
	b.ww(v.bankNext, c.AX)
	if c.AX != 0 {
		b.ww(v.bankDelay, 1)
	}
}

// lightGroupFlash flashes a paid light group, alternating its lights,
// with the phase flipping every 4 frames, and stops when its timer runs
// out.
func (b *Ball) lightGroupFlash() {
	c, v := b.c, &b.v
	if b.rw(v.groupFlash) == 0 {
		return
	}
	t := b.rw(v.groupFlashTimer) - 1
	b.ww(v.groupFlashTimer, t)
	c.SI = b.rw(v.groupFlash)
	c.BX = b.rw(c.SI)
	if t == 0 {
		c.DX = 0
		for {
			c.DI = c.BX
			b.wb(c.DI, b.rb(c.DI)&0xFD)
			c.BX = b.rw(c.DI + 6)
			if c.BX == 0 {
				break
			}
		}
		b.ww(v.groupFlash, 0)
		return
	}
	c.AX = t
	phase := uint8(0xFF)
	if t&4 != 0 {
		phase = 0
	}
	c.CX = c.CX&0xFF00 | uint16(phase)
	c.SetAL(phase)
	for {
		c.DI = c.BX
		b.wb(c.DI+3, c.AL())
		b.wb(c.DI, b.rb(c.DI)|2)
		c.SetAL(^c.AL())
		c.BX = b.rw(c.DI + 6)
		if c.BX == 0 {
			break
		}
	}
}
