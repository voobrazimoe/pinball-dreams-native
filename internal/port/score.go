package port

// Scores are 6-byte packed BCD numbers, lowest byte first. A player record
// holds the score at +0 and a second total at +8; an award record holds
// the points for both at +4 and +0Ch.

const panelRefresh = 0x348

// bcdAdd adds the BCD number at src to the one at dst and asks the score
// panel to show it.
func (b *Ball) bcdAdd(dst, src uint16) {
	c := b.c
	carry := false
	for i := uint16(0); i < 6; i++ {
		c.AX = c.AX&0xFF00 | uint16(c.Add8(b.rb(dst+i), b.rb(src+i), carry))
		c.Daa()
		b.wb(dst+i, c.AL())
		carry = c.CF
	}
	b.ww(b.v.panelTimer, panelRefresh)
}

// awardHitScore pays the award of the last hit to the current player.
// While the ball is held for a stepped award (hold_award_interval set), it
// pays that award's record every interval instead, and on the last step
// releases the ball with sound 8.
func (b *Ball) awardHitScore() {
	v := &b.v
	c := b.c
	var rec uint16
	if interval := b.rw(v.holdInterval); interval != 0 {
		n := b.rw(v.holdCountdown) - 1
		b.ww(v.holdCountdown, n)
		if n != 0 {
			return
		}
		rec = b.rw(v.holdRecord)
		c.BX = rec
		c.AX = interval
		b.ww(v.holdCountdown, interval)
		steps := b.rw(v.holdSteps) - 1
		b.ww(v.holdSteps, steps)
		if steps == 0 {
			b.wb(v.ballHeld, 0)
			b.ww(v.holdInterval, 0)
			b.wb(v.effectRequest, 8)
			return
		}
	} else {
		rec = b.rw(v.hitAward)
		if rec == 0 {
			return
		}
		c.BX = rec
	}
	player := b.rw(v.playerRecord)
	c.SI = player
	c.BP, c.DI = rec+0xC, player+8
	b.bcdAdd(c.DI, c.BP)
	c.BP, c.DI = rec+4, player
	b.bcdAdd(c.DI, c.BP)
}

// bcdSub subtracts the 6 BCD bytes at BP from those at DI; SF tells
// whether it went below zero. It leaves AX 0, like the original.
func (b *Ball) bcdSub() {
	c := b.c
	borrow := false
	for i := uint16(0); i < 6; i++ {
		c.SetAL(c.Sub8(b.rb(c.DI+i), b.rb(c.BP+i), borrow))
		c.Das()
		b.wb(c.DI+i, c.AL())
		borrow = c.CF
	}
	c.AX = 0
}

// addRecordScore adds the two scores of record DI to the player: +0Eh
// to the record's second total (+8), +6 to the score (+0).
func (b *Ball) addRecordScore() {
	c := b.c
	c.BX = b.rw(b.v.playerRecord)
	b.bcdAdd(c.BX+8, c.DI+0x0E)
	b.bcdAdd(c.BX, c.DI+6)
}

// countModeProgress counts the loop mode and the second counted mode in
// the player record when mode DI ends: +16h loops (binary) and +14h
// (BCD); enough loops fire the loop award mode and start over. The other
// mode counts +12h (binary) and +10h (BCD).
func (b *Ball) countModeProgress() {
	c, v := b.c, &b.v
	c.SI = b.rw(v.playerRecord)
	switch c.DI {
	case b.rw(v.loopMode):
		c.DX = b.rw(c.SI + 0x16)
		if c.DX >= b.rw(v.loopsForAward) {
			si := c.SI
			c.DI = b.rw(b.rw(v.loopAwardMode) + 2)
			b.fireTrigger()
			c.SI = si
			b.ww(c.SI+0x14, 0)
			b.ww(c.SI+0x16, 0)
			return
		}
		c.DX++
		b.ww(c.SI+0x16, c.DX)
		b.bcdInc(c.SI + 0x14)
	case b.rw(v.countModeB):
		b.ww(c.SI+0x12, b.rw(c.SI+0x12)+1)
		b.bcdInc(c.SI + 0x10)
	}
}

// bcdInc adds 1 to the 2 BCD bytes at a, leaving the old word in DX and
// AX as it was.
func (b *Ball) bcdInc(a uint16) {
	c := b.c
	c.DX = b.rw(a)
	ax := c.AX
	c.SetAL(c.Add8(c.DL(), 1, false))
	c.Daa()
	b.wb(a, c.AL())
	c.SetAL(c.Add8(c.DH(), 0, c.CF))
	c.Daa()
	b.wb(a+1, c.AL())
	c.AX = ax
}
