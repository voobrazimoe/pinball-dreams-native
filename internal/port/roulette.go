package port

// spinRoulette runs the roulette mode, one call a frame. The first call
// picks a random start entry; each step lights the next entry's light
// (only one is lit) and shows its text, with the steps slowing down,
// until the chase stops and fires the entry's trigger. It returns ZF
// set (from mode_done_flag) when done, clear (mode_busy_flag) while it
// runs.
func (b *Ball) spinRoulette() {
	c, v := b.c, &b.v
	if b.rb(v.rouletteRunning) == 0 {
		b.wb(v.rouletteRunning, 0xFF)
		c.BX = b.rw(v.tickCounter) & 0x7F
		c.SI = b.rw(v.rouletteList)
		c.DI = b.rw(v.rouletteRandom)
		c.DX = uint16(b.rb(c.BX+c.DI)) * 6
		c.SI += c.DX
		b.ww(v.roulettePos, c.SI)
		b.ww(v.rouletteDelay, 0x0A>>2)
		b.ww(v.rouletteSpeed, 0x0A)
		c.Sub8(b.rb(v.modeBusy), 0, false)
		return
	}
	c.SetAL(b.rb(v.playerBit))
	for c.SI = b.rw(v.rouletteList); ; c.SI += 6 {
		c.CX = b.rw(c.SI + 2)
		if int16(c.CX) < 0 {
			break
		}
		if c.CX != 0 {
			c.BX = c.CX
			b.wb(c.BX+1, b.rb(c.BX+1)&^c.AL())
		}
	}
	c.SI = b.rw(v.rouletteList)
	for {
		c.DI = b.rw(v.roulettePos)
		c.CX = b.rw(c.DI + 2)
		if int16(c.CX) < 0 {
			b.ww(v.roulettePos, c.SI)
			continue
		}
		if c.CX != 0 {
			c.BX = c.CX
			b.wb(c.BX+1, b.rb(c.BX+1)|c.AL())
		}
		break
	}
	c.BP = v.rouletteText
	if c.CX = b.rw(c.DI + 4); c.CX != 0 {
		c.BP = c.CX
	}
	di := c.DI
	c.DI = c.BP
	b.call("show_text")
	c.DI = di
	d := b.rw(v.rouletteDelay) - 1
	b.ww(v.rouletteDelay, d)
	if int16(d) < 0 {
		sp := b.rw(v.rouletteSpeed) + 1
		b.ww(v.rouletteSpeed, sp)
		c.AX = 0x32
		if b.rb(v.tableNumber) == 3 {
			c.AX = 0x40
		}
		c.Sub16(sp, c.AX, false)
		if !c.SF {
			di := c.DI
			c.DI = b.rw(c.DI)
			b.fireTrigger()
			c.DI = di
			b.wb(v.rouletteRunning, 0)
			c.Sub8(b.rb(v.modeDone), 0, false)
			return
		}
		c.AX = sp
		b.ww(v.rouletteDelay, sp>>2)
		c.DI += 6
	}
	b.ww(v.roulettePos, c.DI)
	c.Sub8(b.rb(v.modeBusy), 0, false)
}
