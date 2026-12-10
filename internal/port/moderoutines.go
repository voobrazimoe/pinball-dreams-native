package port

// Per-mode routines (mode record +16h), run by mode_queue_update when a
// mode ends, with DI the mode record and BP the player record.

// modeStepAndLight moves the step counter of the mode's trigger (+28h)
// on unless the next step is a control entry, lights the first unlit
// light of its light group (+2Ah) unless that one has flag 8, and
// reloads its timer record (+2Ch). Only DX changes.
func (b *Ball) modeStepAndLight() {
	c, v := b.c, &b.v
	ax, bx, cx, si, di := c.AX, c.BX, c.CX, c.SI, c.DI
	if t := b.rw(c.DI + 0x28); t != 0 {
		s := t + 2 + uint16(b.rb(v.playerNumber))
		n := b.rb(s) + 1
		b.wb(s, n)
		if int16(b.rw(t+uint16(n)*2+0x0A)) < 0 {
			b.wb(s, n-1)
		}
	}
	if g := b.rw(c.DI + 0x2A); g != 0 {
		for l := b.rw(g); l != 0; l = b.rw(l + 6) {
			c.SetDL(b.rb(v.playerBit))
			if b.rb(l+1)&c.DL() != 0 {
				continue
			}
			if b.rb(l)&8 == 0 {
				b.wb(l+1, b.rb(l+1)|c.DL())
			}
			break
		}
	}
	if t := b.rw(c.DI + 0x2C); t != 0 {
		c.DX = b.rw(t + 2)
		b.ww(t, c.DX)
	}
	c.AX, c.BX, c.CX, c.SI, c.DI = ax, bx, cx, si, di
}

// awardExtraBall lights the extra ball light and counts the extra ball.
func (b *Ball) awardExtraBall() {
	c, v := b.c, &b.v
	c.BX = b.rw(v.extraBallLight)
	b.wb(c.BX+1, 0xFF)
	b.wb(v.extraBalls, b.rb(v.extraBalls)+1)
}

// collectLockJackpot pays the jackpot once, and once more per locked
// ball (the original reads it at lock entry + cell_arm), shows the count on the jackpot text, resets the jackpot and the
// locks.
func (b *Ball) collectLockJackpot() {
	c, v := b.c, &b.v
	for i := uint16(0); i < 8; i += 2 {
		c.AX = b.rw(v.jackpot + i)
		b.ww(v.shownScore+i, c.AX)
	}
	c.SetDL(1)
	c.DI = c.BP
	b.bcdAdd(c.DI, v.jackpot)
	c.BX = b.rw(v.lockHoles)
	for i := 0; i < 2; i++ {
		if i == 1 {
			c.BX += 6
		}
		if b.rb(c.BX+v.cellArm) != 0 {
			c.SetDL(c.DL() + 1)
			c.DI = c.BP
			b.bcdAdd(c.DI, v.jackpot)
		}
	}
	c.SetDL(c.DL() + '0')
	c.DI = b.rw(v.scoreTexts[3])
	b.wb(c.DI+8, c.DL())
	for i := uint16(0); i < 8; i += 2 {
		c.AX = b.rw(v.jackpotStart + i)
		b.ww(v.jackpot+i, c.AX)
	}
	b.call("reset_locks")
	b.wb(v.locksArmed, 0)
	b.wb(v.lockChanged, 0)
}

// addHoldPool adds the hold pool to the player's score.
func (b *Ball) addHoldPool() {
	c, v := b.c, &b.v
	c.BX = b.rw(v.playerRecord)
	c.DI, c.BP = c.BX, v.holdPool
	b.bcdAdd(c.DI, c.BP)
}
