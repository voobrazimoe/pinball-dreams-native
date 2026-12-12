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
	b.showJackpot()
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
	b.resetLocks()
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

// doubleScore doubles the player's score (+0), doubleBonus the second
// total (+8), through a copy in double_scratch.
func (b *Ball) doubleScore() { b.doubleAt(0) }
func (b *Ball) doubleBonus() { b.doubleAt(8) }

func (b *Ball) doubleAt(off uint16) {
	c, v := b.c, &b.v
	c.ES = c.DS
	c.BX = b.rw(v.playerRecord)
	b.copyWords(c.BX+off, v.doubleScratch)
	c.DI, c.BP = c.BX+off, v.doubleScratch
	b.bcdAdd(c.DI, c.BP)
}

// copyWords copies 4 words from si to di like rep movsw (forward).
func (b *Ball) copyWords(si, di uint16) {
	c := b.c
	c.SI, c.DI = si, di
	for c.CX = 4; c.CX != 0; c.CX-- {
		c.Movsw()
	}
}

// holdBonus keeps the bonus for the next ball.
func (b *Ball) holdBonus() { b.wb(b.v.bonusHeld, 0xFF) }

// showProgressMessage shows the progress message for the player's loop
// count (player record +16h), if the list has one.
func (b *Ball) showProgressMessage() {
	c, v := b.c, &b.v
	c.CX = (b.rw(c.BP+0x16) - 1) << 1
	bx, si := c.BX, c.SI
	c.BX = b.rw(v.progressMessages)
	c.SI = c.CX
	c.CX = b.rw(c.BX + c.SI)
	if int16(c.CX) >= 0 {
		c.SetAL(b.rb(c.DI + 2))
		if c.AL() >= b.rb(v.messagePrio) {
			b.wb(v.messagePrio, c.AL())
			b.ww(v.currentMessage, c.CX)
			c.SI = c.CX
			b.wb(c.SI+1, 0)
		}
	}
	c.BX, c.SI = bx, si
}

// collectJackpot adds the jackpot to the score and resets it.
func (b *Ball) collectJackpot() {
	c, v := b.c, &b.v
	b.showJackpot()
	c.AX = c.DS
	c.ES = c.AX
	c.BX = b.rw(v.playerRecord)
	c.DI, c.BP = c.BX, v.jackpot
	b.bcdAdd(c.DI, c.BP)
	b.copyWords(v.jackpotStart, v.jackpot)
}

// raiseJackpot adds the jackpot step to the jackpot and shows it.
func (b *Ball) raiseJackpot() {
	c, v := b.c, &b.v
	c.DI, c.BP = v.jackpot, v.jackpotStep
	b.bcdAdd(c.DI, c.BP)
	b.showJackpot()
}

// showJackpot copies the jackpot to the score the panel texts show.
func (b *Ball) showJackpot() {
	c, v := b.c, &b.v
	for i := uint16(0); i < 8; i += 2 {
		c.AX = b.rw(v.jackpot + i)
		b.ww(v.shownScore+i, c.AX)
	}
}

// checkHoleCapture: once the locks are lit, the mode's hole keeps the
// ball (game state 4, music 0Eh). The _2 and _3 variants also mark
// their hole. ZF comes from mode_done_flag.
func (b *Ball) checkHoleCapture(mark uint16) {
	v := &b.v
	if b.rb(v.locksArmed) != 0 {
		b.wb(v.musicRequest, 0x0E)
		b.wb(v.lockChanged, 0xFF)
		b.ww(v.gameState, 4)
		b.wb(v.ballHeld, 0xFF)
		b.wb(v.holeBusy, 0xFF)
		if mark != 0 {
			b.ww(mark, 1)
		}
	}
	b.c.Sub8(b.rb(v.modeDone), 0, false)
}

// setBonusMultiplier returns the mode routine that sets the bonus
// multiplier to n.
func (b *Ball) setBonusMultiplier(n uint8) func() {
	return func() { b.wb(b.v.bonusMultiplier, n) }
}

// addMatchingScore compares four words independently, in memory order.
// A later record wins only if none of its words is smaller than the
// current player's. The current score is added to the selected record.
func (b *Ball) addMatchingScore() {
	c, v := b.c, &b.v
	c.BX = b.rw(v.playerRecord)
	c.SI = v.playerRecordsData
	for off := uint16(0); off < 8; off += 2 {
		c.AX = b.rw(c.BX + off)
		b.ww(v.triggerUnused+off, c.AX)
	}
	c.DI = c.SI
	c.SetDL(b.rb(v.lastPlayer))
	for {
		c.SetDL(c.DL() - 1)
		if int8(c.DL()) < 0 {
			break
		}
		c.SI += 0x98
		matches := true
		for off := uint16(0); off < 8; off += 2 {
			c.AX = b.rw(c.SI + off)
			if b.rw(v.triggerUnused+off) > c.AX {
				matches = false
				break
			}
		}
		if matches {
			c.DI = c.SI
		}
	}
	c.BP = c.BX
	b.bcdAdd(c.DI, c.BP)
}

func (b *Ball) switchGameRecord() {
	c, v := b.c, &b.v
	b.wb(v.musicRequest, 0x11)
	mask := b.rb(v.playerBit)
	on, off := v.table3GameRecord, v.previousGameRecord
	b.wb(on+0x22, b.rb(on+0x22)|mask)
	c.BX = off
	c.SetAL(^mask)
	b.wb(off+0x22, c.Logic8(b.rb(off+0x22)&^mask))
}

func (b *Ball) armLockLights() {
	c, v := b.c, &b.v
	if b.rb(v.lockChanged) == 0 {
		b.wb(v.locksArmed, 0xff)
		c.SetDL(b.rb(v.playerBit))
		for c.SI = b.rw(v.lockHoles); int16(b.rw(c.SI)) >= 0; c.SI += 6 {
			c.CX = b.rw(c.SI + 2)
			if c.CX == 0 {
				continue
			}
			c.DI = c.CX
			b.wb(c.DI, b.rb(c.DI)|0x14)
			b.wb(c.DI+1, b.rb(c.DI+1)|c.DL())
		}
	}
	c.Sub8(b.rb(v.modeDone), 0, false)
}
