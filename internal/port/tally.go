package port

// tallyBonus counts the bonus (player record +8) into the score on the
// panel, a step every few frames, running the frames itself; it returns
// with ZF set. It is not checked call by call (it runs frames), only
// through the dumps and its parts (tally_step, show_tally_score).
func (b *Ball) tallyBonus() {
	c, v := b.c, &b.v
	b.ww(v.tallyTimer, 0x46)
	b.ww(v.tallyDigit, 0x0F)
	b.ww(v.multiballInterval, 4)
	for i := uint16(0); i < 8; i += 2 {
		c.AX = b.rw(v.tallyUnitStart + i)
		b.ww(v.tallyUnit+i, c.AX)
	}
	c.BX = b.rw(v.playerRecord)
	for i := uint16(0); i < 8; i += 2 {
		c.AX = b.rw(c.BX + 8 + i)
		b.ww(v.tallyScore+i, c.AX)
	}
	c.DI = b.rw(v.tallyMessage)
	b.showText()
	for {
		b.call("wait_vsync")
		// through the routine table, so the check compares each one
		b.call("show_tally_score")
		b.call("light_update")
		b.call("tally_step")
		if c.AX != 0 {
			break
		}
	}
	c.AX = 0x1E
	b.call("wait_frames")
	b.showTallyScore()
	c.AX = 0x28
	b.call("wait_frames")
	c.AX = 0
	c.Logic16(0)
}

// tallyStep moves one unit of the bonus into the score every
// tally_timer frames (sound 11h). The unit starts at the lowest digit
// and moves a digit up once that digit of the bonus is counted out. AX
// is FFFFh when the bonus is all counted.
func (b *Ball) tallyStep() {
	c, v := b.c, &b.v
	t := b.rw(v.tallyTimer) - 1
	b.ww(v.tallyTimer, t)
	if t != 0 {
		c.AX = 0
		return
	}
	c.AX = b.rw(v.multiballInterval)
	b.ww(v.tallyTimer, c.AX)
	c.BX = b.rw(v.playerRecord)
	c.SI, c.DI, c.BP = c.BX, v.tallyScore, v.tallyUnit
	b.ww(v.tallyUnitPtr, c.BP)
	b.ww(v.tallyScorePtr, v.tallyScore)
	c.CX = 0x0F - b.rw(v.tallyDigit)
	c.DX = c.CX
	c.CX >>= 1
	n := b.rb(v.tallyScore + c.CX)
	odd := c.DL()&1 != 0
	c.SetDL(c.DL() >> 1)
	if odd {
		n &= 0xF0
	} else {
		n &= 0x0F
	}
	b.wb(v.tallyNibble, n)
	if n == 0 {
		b.tallyNextDigit()
		return
	}
	b.wb(v.effectRequest, 0x11)
	bx := c.BX
	c.BX = b.rw(v.tallyUnitPtr)
	borrow := false
	for i := 0; i < 6; i++ {
		c.SetAL(c.Sub8(b.rb(c.DI), b.rb(c.BX), borrow))
		c.Das()
		borrow = c.CF
		b.wb(c.DI, c.AL())
		c.BX++
		c.DI++
	}
	b.ww(v.tallyUnitPtr, c.BX)
	c.BX = bx
	carry := false
	for i := 0; i < 6; i++ {
		c.SetAL(c.Add8(b.rb(c.SI), b.rb(c.BP), carry))
		c.Daa()
		carry = c.CF
		b.wb(c.SI, c.AL())
		c.BP++
		c.SI++
	}
	c.AX = 0
}

// tallyNextDigit moves the unit a digit up; the tally is done when no
// digit is left or the bonus is zero.
func (b *Ball) tallyNextDigit() {
	c, v := b.c, &b.v
	d := b.rw(v.tallyDigit) - 1
	b.ww(v.tallyDigit, d)
	if d == 0 {
		c.AX = 0xFFFF
		return
	}
	for k := 0; k < 4; k++ {
		carry := false
		for i := uint16(0); i < 8; i += 2 {
			w := b.rw(v.tallyUnit + i)
			b.ww(v.tallyUnit+i, w<<1|bit(carry))
			carry = w&0x8000 != 0
		}
		c.CF = carry
	}
	for i := uint16(0); i < 8; i += 2 {
		if b.rw(v.tallyScore+i) != 0 {
			c.AX = b.rw(v.multiballInterval)
			b.ww(v.tallyTimer, c.AX)
			c.AX = 0
			return
		}
	}
	c.AX = 0xFFFF
}

func bit(b bool) uint16 {
	if b {
		return 1
	}
	return 0
}
