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
