package port

// updateScorePanel writes the numbers into the panel texts: player and
// ball, the score just awarded into the texts that show it, the hold
// pool, the bonus multiplier, and on table 0 a counter of the player.
//
// The bonus multiplier goes through daa, so the flags the digit loop
// leaves are kept as the original leaves them.
func (b *Ball) updateScorePanel() {
	c, v := b.c, &b.v
	c.BX = b.rw(v.ballText)
	c.SetAL(b.rb(v.playerNumber) + '1')
	b.wb(c.BX+8, c.AL())
	c.SetAL(3 - b.rb(v.ballsLeft) + '1')
	b.wb(c.BX+0x12, c.AL())
	for _, t := range []uint16{v.scoreTexts[0], v.scoreTexts[1], v.scoreTexts[2]} {
		b.bcdText(v.shownScore, b.rw(t)+0x13)
	}
	b.bcdText(v.holdPool, b.rw(v.holdMessage)+0x13)
	c.Logic8(b.rb(v.tableNumber) & 2)
	if b.rb(v.tableNumber)&2 != 0 {
		b.bcdText(v.shownScore, b.rw(v.scoreTexts[3])+0x13)
	}
	c.BX = b.rw(v.bonusText)
	c.SetAL(b.rb(v.bonusMultiplier))
	c.Daa()
	hi, lo := c.AL()>>4+'0', c.AL()&0x0F+'0'
	if hi == '0' {
		hi = ' '
	}
	c.SetAL(lo)
	c.SetDL(hi)
	b.wb(c.BX+0x0B, lo)
	b.wb(c.BX+0x0A, hi)
	if b.rb(v.tableNumber) != 0 {
		return
	}
	c.BX = v.counterText
	c.SI = b.rw(v.playerRecord)
	n := b.rb(c.SI + 0x10)
	c.SetAL(n>>4 + '0')
	c.SetDL(n&0x0F + '0')
	b.wb(c.BX+5, c.AL())
	b.wb(c.BX+6, c.DL())
}

// bcdText writes the 4 BCD bytes at si (low byte first) as 8 digits
// ending at di, leaving the registers and flags of the original loop.
func (b *Ball) bcdText(si, di uint16) {
	c := b.c
	c.SI, c.DI = si, di
	for c.CX = 4; c.CX != 0; c.CX-- {
		n := b.rb(c.SI)
		c.SI++
		c.SetAL(n>>4 + '0')
		c.SetDL(c.Add8(n&0x0F, '0', false))
		b.wb(c.DI, c.DL())
		c.DI--
		b.wb(c.DI, c.AL())
		c.DI = c.Dec16(c.DI)
	}
}
