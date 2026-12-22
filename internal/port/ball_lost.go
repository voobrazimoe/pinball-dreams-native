package port

// Game states that run frames of their own. They are not compared call
// by call; they call their parts through the routine table (b.call), so
// the check still compares those, and the dumps cover the rest.

// stateBallLost (game state 6): the ball rolls out for 17 frames, then
// the bonus is counted (not after a tilt), a held bonus is counted
// again, and the counted steps of player record +10h are paid out. Then
// an extra ball, the next player, or game over. When a lock hole locked
// a ball this frame instead, the locked ball is put back in play.
func (b *Ball) stateBallLost() {
	c, v := b.c, &b.v
	b.wb(v.musicRequest, 0x80)
	b.ballSpriteOn(false)
	b.wb(v.flippersOff, 0xFF)
	for i := 0; i < 17; i++ {
		b.call("ball_frame")
		b.call("scroll_update")
	}
	b.copy8(v.savedScore, b.rw(v.playerRecord)+8)
	b.waitFrames(0x19)
	b.wb(v.musicRequest, 7)
	if b.rb(v.tilted) == 0 && b.rb(v.lockChanged) != 0 {
		b.releaseLocked()
		return
	}
	b.ww(v.biasY, 0)
	b.call("light_groups_clear_forced")
	b.ww(v.tallyTimer, 0x46)
	b.wb(v.flippersOff, 0xFF)
	b.wb(v.ballHeld, 0xFF)
	c.DI = b.rw(v.lostMessage)
	b.call("show_text")
	for {
		b.waitFrames(1)
		b.call("wait_vsync")
		b.ww(v.tallyTimer, b.rw(v.tallyTimer)-1)
		if b.rw(v.tallyTimer) == 0 {
			break
		}
	}
	if b.rb(v.tilted) == 0 {
		for {
			b.call("end_of_ball_bonus")
			b.call("show_tally_score")
			b.waitFrames(0x14)
			if b.rb(v.bonusHeld) == 0 {
				break
			}
			c.DI = v.heldText
			b.call("show_text")
			b.waitFrames(0x46)
			b.wb(v.bonusHeld, 0)
			b.copy8(b.rw(v.playerRecord)+8, v.savedScore)
		}
		c.BP = b.rw(b.rw(v.playerRecord) + 0x10)
		b.ww(v.countLeft, c.BP)
		for {
			b.waitFrames(5)
			if b.rw(v.countLeft) == 0 {
				break
			}
			b.wb(v.effectRequest, 0x12)
			c.DI = b.rw(v.countMessage)
			c.SI = c.DI + b.rw(v.countWidth)
			c.AX = b.rw(v.countLeft)
			// the count in digits, high zeros left out, then a blank
			for c.DX = 1; ; {
				c.CX = c.AX
				if c.CX == 0 {
					break
				}
				c.CX = c.CX&0xF + 0x30
				c.SI--
				b.wb(c.SI, c.CL())
				c.AX >>= 4
				c.DX--
				if int16(c.DX) < 0 {
					break
				}
			}
			c.SI--
			b.wb(c.SI, 0x20)
			b.call("show_text")
			b.call("add_count_points")
			ax := c.AX
			c.BX, c.SI = v.countLeft, v.countStep
			c.SetAL(c.Sub8(b.rb(c.BX), b.rb(c.SI), false))
			c.Das()
			b.wb(c.BX, c.AL())
			c.SetAL(c.Sub8(b.rb(c.BX+1), b.rb(c.SI+1), c.CF))
			c.Das()
			b.wb(c.BX+1, c.AL())
			c.AX = ax
		}
		if !b.QuickServe {
			b.waitFrames(0x23)
		}
		c.DI = v.finalText
	}
	if b.rb(v.extraBalls) == 0 {
		c.SetAL(b.rb(v.playerNumber) + 1)
		c.SetCL(b.rb(v.lastPlayer))
		b.wb(v.playerBit, b.rb(v.playerBit)<<1)
		b.wb(v.playerNumber, c.AL())
		if c.CL() < c.AL() {
			b.call("next_player_or_game_over")
			return
		}
	}
	b.call("serve_next_ball")
}

// releaseLocked puts the first locked ball of the lock holes back in
// play, from its hole's start position and speeds, and goes back to
// state 5.
func (b *Ball) releaseLocked() {
	c, v := b.c, &b.v
	for c.BX = b.rw(v.lockHoles); int16(b.rw(c.BX+4)) >= 0; c.BX += 6 {
	}
	b.ww(c.BX+4, 0)
	if c.SI = b.rw(c.BX + 2); c.SI != 0 {
		c.SetAL(^b.rb(v.playerBit))
		b.wb(c.SI+1, b.rb(c.SI+1)&c.AL())
		b.wb(c.SI, b.rb(c.SI)&0xEB)
	}
	c.BX = b.rw(c.BX)
	b.ww(v.ballDX, b.rw(c.BX+0xA))
	b.ww(v.ballDY, b.rw(c.BX+0xC))
	b.ww(v.ballX+1, b.rw(c.BX+0xE)<<2)
	b.ww(v.ballY+1, b.rw(c.BX+0x10)<<2)
	b.wb(v.locksArmed, 0)
	c.SetAL(0)
	for c.BX = b.rw(v.lockHoles); ; c.BX += 6 {
		w := b.rw(c.BX + 4)
		if w != 0 && int16(w) >= 0 {
			break
		}
		if w != 0 {
			c.SetAL(0xFF)
		}
	}
	b.wb(v.lockChanged, c.AL())
	b.wb(v.flippersOff, 0)
	b.wb(v.ballHeld, 0)
	b.wb(v.holeBusy, 0)
	b.ballSpriteOn(true)
	b.wb(v.ballLost, 0)
	b.ww(v.gameState, 5)
	b.wb(v.musicRequest, 0)
}

// endOfBallBonus counts the bonus after a lost ball: with a multiplier
// above 1, each step 2x, 3x .. shows the multiplier and adds the bonus
// once more to the second total; then the bonus is tallied into the
// score like tally_bonus.
func (b *Ball) endOfBallBonus() {
	c, v := b.c, &b.v
	b.ww(v.tallyTimer, 0x46)
	b.ww(v.tallyDigit, 0x0F)
	b.ww(v.multiballInterval, 4)
	b.copy8(v.tallyUnit, v.tallyUnitStart)
	c.BX = b.rw(v.playerRecord)
	b.copy8(v.tallyScore, c.BX+8)
	c.DI = v.multiplierText
	b.wb(c.DI+8, 0x30)
	b.wb(c.DI+9, 0x31)
	b.call("show_text")
	c.CX = uint16(b.rb(v.bonusMultiplier)) - 1
	if c.CX != 0 {
		c.SetDL(1)
		for {
			b.wb(v.effectRequest, 0x10)
			c.SetAL(c.Add8(c.DL(), 1, false))
			c.Daa()
			c.SetDL(c.AL())
			bx, cx, dx := c.BX, c.CX, c.DX
			b.call("show_total_score")
			b.call("light_update")
			b.waitFrames(0x1E)
			c.BX, c.CX, c.DX = bx, cx, dx
			if c.CX == 0 {
				break
			}
			c.DI = v.multiplierText
			b.wb(c.DI+8, c.DL()>>4+0x30)
			b.wb(c.DI+9, c.DL()&0xF+0x30)
			cx, dx = c.CX, c.DX
			b.call("show_text")
			c.DI = c.BX + 8
			c.BP = v.tallyScore
			b.call("bcd_add")
			c.CX, c.DX = cx, dx
			c.CX--
			if int16(c.CX) < 0 {
				break
			}
		}
		b.copy8(v.tallyScore, b.rw(v.playerRecord)+8)
	}
	for {
		b.call("wait_vsync")
		b.call("show_tally_score")
		b.call("light_update")
		b.call("tally_step")
		if c.AX != 0 {
			break
		}
	}
	b.waitFrames(0x1E)
	b.call("show_tally_score")
	// the quick serve goes on to the next ball without the last pauses
	if !b.QuickServe {
		b.waitFrames(0x1E)
	}
}

// addCountPoints adds count_points to the player's score.
func (b *Ball) addCountPoints() {
	c := b.c
	c.SI = b.v.countPoints
	c.DI = b.rw(b.v.playerRecord) + 4
	carry := false
	for i := uint16(0); i < 6; i++ {
		c.SetAL(c.Add8(b.rb(c.DI+i), b.rb(c.SI+i), carry))
		c.Daa()
		b.wb(c.DI+i, c.AL())
		carry = c.CF
	}
}
