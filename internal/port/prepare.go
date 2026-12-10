package port

// startPos puts the ball at its start position: ball_x/ball_y are 24
// bits (1/1024 pixel), the start 32 bits (1/8192 pixel).
func (b *Ball) startPos() {
	c, v := b.c, &b.v
	set := func(lo, hi, dst uint16) {
		p := int32(uint32(b.rw(hi))<<16|uint32(b.rw(lo))) >> 3
		c.AX, c.DX = uint16(p), uint16(p>>16)
		b.ww(dst, c.AX)
		b.wb(dst+2, c.DL())
	}
	set(v.startX, v.startXHi, v.ballX)
	set(v.startY, v.startYHi, v.ballY)
}

// prepareBall puts the ball in the plunger lane and resets the table
// for a new ball.
func (b *Ball) prepareBall() {
	c, v := b.c, &b.v
	b.startPos()
	b.ww(v.ballDX, 0)
	b.ww(v.ballDY, 0)
	b.ww(v.gravityX, 0)
	b.ww(v.gravityY, 9)
	c.AX = uint16(b.rb(v.difficulty) - 1)
	b.ww(v.gravityY, b.rw(v.gravityY)+2*c.AX)
	b.wb(v.flipperPressed, 0)
	b.wb(v.pendingEvent, 0xFF)
	b.wb(v.flippersOff, 0)
	b.wb(v.ballLost, 0)
	b.wb(v.nudgePhase, 0)
	b.ww(v.biasY, 0)
	b.wb(v.tilted, 0)
	b.wb(v.nudgeCount, 0)
	b.clearTargetLights()
	b.resetBallState()
	b.lightGroupsClearForced()
	b.resetModesForBall()
	b.lightRandom()
	b.tableBallStart()
	b.clearModeTimers()
	b.resetLampPalette()
}

// resetBallState clears the per-ball state: messages, the running mode,
// holes and locks, the bonus unless it was held, flashes, the
// multiplier, the mode queue and the current rectangle lists (back to
// the lower layer).
func (b *Ball) resetBallState() {
	c, v := b.c, &b.v
	b.startPos()
	c.BX = b.rw(v.playerRecord)
	b.ww(v.currentMessage, 0)
	b.wb(v.messagePrio, 0)
	b.ww(v.activeMode, 0)
	b.ww(v.ballDX, 0)
	b.ww(v.ballDY, 0)
	b.wb(v.ballHeld, 0)
	b.wb(v.holeReleasing, 0)
	b.wb(v.holeBusy, 0)
	b.resetLocks()
	if b.rb(v.bonusHeld) == 0 {
		for i := uint16(8); i <= 0x0E; i += 2 {
			b.ww(c.BX+i, 0)
		}
	}
	b.wb(v.ballFlag9E, 0)
	b.wb(v.ballFlag9B, 0)
	b.wb(v.bonusHeld, 0)
	b.ww(v.groupFlash, 0)
	b.ww(v.groupFlashTimer, 0)
	b.ww(v.multiballInterval, 0)
	b.wb(v.locksArmed, 0)
	b.wb(v.lockChanged, 0)
	b.wb(v.bonusMultiplier, 1)
	b.ww(v.queueEnd, v.triggerQueue)
	b.ww(v.queueStart, v.triggerQueue)
	for i := 0; i < 3; i++ {
		c.AX = b.rw(v.rectsLo[i])
		b.ww(v.rects[i], c.AX)
	}
}

// clearTargetLights switches off, for the current player, the targets
// of both layers; type 1 and 8 targets of a chain take their followers
// (+4) with them, the light update running for each.
func (b *Ball) clearTargetLights() {
	c, v := b.c, &b.v
	c.DI = b.rw(v.rectsLo[2])
	b.clearTargetLightsOf()
	c.DI = b.rw(v.rectsHi[2])
	b.clearTargetLightsOf()
}

func (b *Ball) clearTargetLightsOf() {
	c, v := b.c, &b.v
	c.SetDL(^b.rb(v.playerBit))
	for ; ; c.DI += 0x0A {
		c.AX = b.rw(c.DI + 8)
		if c.AX == 0xFFFF {
			return
		}
		for c.SI = b.rw(c.AX); ; c.SI = b.rw(c.SI + 4) {
			b.wb(c.SI+1, b.rb(c.SI+1)&c.DL())
			c.SetCL(b.rb(c.SI) & 0x7F)
			if c.CL() != 1 && c.CL() != 8 {
				break
			}
			c.BX = c.SI
			b.lightUpdate()
			if b.rw(c.SI+4) == 0 {
				break
			}
		}
	}
}

// tableBallStart fires the start trigger of tables 1 and 3; table 3
// also stops one mode for the player.
func (b *Ball) tableBallStart() {
	c, v := b.c, &b.v
	switch b.rb(v.tableNumber) {
	case 1:
		c.DI = v.table1Start
		b.fireTrigger()
	case 3:
		c.DI = v.table3Start
		b.fireTrigger()
		c.DI = v.table3Mode
		c.SetAL(^b.rb(v.playerBit))
		b.wb(c.DI+0x22, b.rb(c.DI+0x22)&c.AL())
	}
}

// clearModeTimers zeroes the timers of the timed modes.
func (b *Ball) clearModeTimers() {
	c, v := b.c, &b.v
	for c.SI = b.rw(v.timedModes); ; {
		c.AX = b.rw(c.SI)
		c.SI += 2
		if int16(c.AX) < 0 {
			return
		}
		c.DI = c.AX
		b.ww(c.DI+0x26, 0)
	}
}

// resetLampPalette copies the unlit lamp colors into the palette and
// lights the lamps lit for the current player. Registers are kept.
func (b *Ball) resetLampPalette() {
	c, v := b.c, &b.v
	save := b.regs()
	n := b.rw(v.paletteColors) * 3
	src := b.rw(v.lampOffPalette)
	for i := uint16(0); i < n; i++ {
		b.wb(v.lampPalette+i, c.RB(b.lampSeg, src+i))
	}
	for c.BX = b.rw(v.lightGroups); ; {
		c.AX = b.rw(c.BX)
		c.BX += 2
		if int16(c.AX) < 0 {
			break
		}
		for c.SI = b.rw(c.AX); ; c.SI = b.rw(c.SI + 6) {
			c.SetAL(b.rb(v.playerBit))
			if b.rb(c.SI+1)&c.AL() != 0 {
				si := c.SI
				c.SI = b.rw(c.SI + 4)
				b.lampColor(true)
				c.SI = si
			}
			if b.rw(c.SI+6) == 0 {
				break
			}
		}
	}
	b.setRegs(save)
}

// serveNextBall prepares the ball and serves it (game state 3).
func (b *Ball) serveNextBall() {
	b.prepareBall()
	b.ww(b.v.gameState, 3)
}

// nextPlayerOrGameOver counts the ball played; after the last ball the
// game is over (state 7), else the next ball goes to player 1.
func (b *Ball) nextPlayerOrGameOver() {
	c, v := b.c, &b.v
	b.wb(v.ballsPlayed, b.rb(v.ballsPlayed)+1)
	b.wb(v.ballsLeft, b.rb(v.ballsLeft)-1)
	c.SetAL(b.rb(v.ballsPerGame))
	if b.rb(v.ballsPlayed) == c.AL() {
		b.ww(v.gameState, 7)
		return
	}
	b.wb(v.playerNumber, 0)
	b.wb(v.playerBit, 1)
	b.serveNextBall()
}

// statePlay is one frame of play (game state 5): the ball, the tilt,
// the plunger, the rules and the scroll. A lost ball goes to state 6;
// Esc stops the music and goes back to the attract mode (state 2).
func (b *Ball) statePlay() {
	c, v := b.c, &b.v
	b.ww(v.tickCounter, b.rw(v.tickCounter)+1)
	// through the routine table, so the check still compares each one
	for _, r := range []string{"scroll_follow_ball", "ball_frame", "check_tilt", "plunger_update", "rules_update", "scroll_update"} {
		b.call(r)
	}
	if b.rb(v.ballLost) != 0 {
		b.ww(v.gameState, 6)
	}
	c.BX = v.keyState
	c.AX = 0x200
	c.SetAL(b.rb(c.BX + uint16(c.AL())))
	if c.AH()&c.AL() != 0 {
		b.call("clear_keyboard_state")
		b.wb(v.musicAll, 0)
		b.ww(v.gameState, 2)
	}
}
