package port

// Game states that run frames of their own. They are not compared call
// by call; they call their parts through the routine table (b.call), so
// the check still compares those, and the dumps cover the rest.

// lightGroupsClearAll switches every light of the light groups off for
// all players and stops their flashing.
func (b *Ball) lightGroupsClearAll() {
	c, v := b.c, &b.v
	for c.BX = b.rw(v.lightGroups); ; {
		c.AX = b.rw(c.BX)
		c.BX += 2
		if int16(c.AX) < 0 {
			return
		}
		for c.SI = b.rw(c.AX); ; c.SI = b.rw(c.SI + 6) {
			b.wb(c.SI, b.rb(c.SI)&0xFD)
			b.wb(c.SI+1, 0)
			if b.rw(c.SI+6) == 0 {
				break
			}
		}
	}
}

// stateTilt (game state 9): the flippers die, the lights go out and the
// bonus is lost; the ball rolls on until it is lost (state 6).
func (b *Ball) stateTilt() {
	c, v := b.c, &b.v
	b.wb(v.musicRequest, 6)
	b.wb(v.nudgePhase, 0)
	b.ww(v.biasY, 0)
	b.wb(v.flippersOff, 0xFF)
	b.wb(v.ballHeld, 0)
	b.wb(v.tilted, 0xFF)
	b.call("light_groups_clear_all")
	c.BX = b.rw(v.playerRecord)
	for i := uint16(0x0C); i <= 0x12; i += 2 {
		b.ww(c.BX+i, 0)
	}
	for {
		b.ww(v.tickCounter, b.rw(v.tickCounter)+1)
		for _, r := range []string{"scroll_follow_ball", "ball_frame", "plunger_update", "scroll_update", "find_bumper_hit", "find_slingshot_hit"} {
			b.call(r)
		}
		c.DI = v.tiltText
		b.call("show_text")
		b.call("light_update")
		b.call("target_timers")
		if b.rb(v.ballLost) != 0 {
			break
		}
	}
	b.ww(v.gameState, 6)
}

// ballSprite shows (on) or hides the ball sprite.
func (b *Ball) ballSpriteOn(on bool) {
	v := &b.v
	if on {
		b.ww(v.ballSprite, b.rw(v.ballSprite)|1)
		b.wb(v.spriteFlags, b.rb(v.spriteFlags)|3)
		return
	}
	b.ww(v.ballSprite, b.rw(v.ballSprite)&0xFFFE)
	b.wb(v.spriteFlags, b.rb(v.spriteFlags)&0xFE|2)
}

func (b *Ball) waitFrames(n uint16) {
	b.c.AX = n
	b.call("wait_frames")
}

func (b *Ball) copy8(dst, src uint16) {
	for i := uint16(0); i < 8; i += 2 {
		b.ww(dst+i, b.rw(src+i))
	}
}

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

// escPressed is the Esc test of the play loops (key_state bit 1 of the
// first byte, through xlat).
func (b *Ball) escPressed() bool {
	c := b.c
	c.BX = b.v.keyState
	c.AX = 0x200
	c.SetAL(b.rb(c.BX + uint16(c.AL())))
	return c.AH()&c.AL() != 0
}

// stateServeBall (game state 3): a new ball is prepared, the jingles
// play and the ball waits in the plunger lane until it is shot out past
// plunger_exit_x (state 5). Esc goes back to the attract mode.
func (b *Ball) stateServeBall() {
	b.wb(b.v.gameRunning, 0xFF)
	b.call("prepare_ball")
	b.serveBall()
}

// stateBallHeld (game state 4): a hole took the ball. The ball goes to
// the start position, the rules are reset for it and the table scrolls
// down to the plunger lane, then it is served like a new ball.
func (b *Ball) stateBallHeld() {
	c, v := b.c, &b.v
	b.ballSpriteOn(false)
	// start position: 1/128 pixel to 1/1024 (24 bits)
	pos := func(lo, hi, dst uint16) {
		x := uint32(b.rw(hi))<<16 | uint32(b.rw(lo))
		x = uint32(int32(x) >> 3)
		c.AX, c.DX = uint16(x), uint16(x>>16)
		b.ww(dst, c.AX)
		b.wb(dst+2, c.DL())
	}
	pos(v.startX, v.startXHi, v.ballX)
	pos(v.startY, v.startYHi, v.ballY)
	c.BX = b.rw(v.playerRecord)
	b.ww(v.currentMessage, 0)
	b.wb(v.messagePrio, 0)
	b.ww(v.activeMode, 0)
	b.ww(v.ballDX, 0)
	b.ww(v.ballDY, 0)
	b.wb(v.ballHeld, 0)
	b.wb(v.holeReleasing, 0)
	b.wb(v.holeBusy, 0)
	b.ww(v.queueEnd, v.triggerQueue)
	b.ww(v.queueStart, v.triggerQueue)
	for i := range v.rects {
		c.AX = b.rw(v.rectsLo[i])
		b.ww(v.rects[i], c.AX)
	}
	for {
		b.call("light_update")
		b.ww(v.scrollSpeed, 0x4000)
		b.ww(v.scrollSpeedHi, 0)
		b.call("scroll_update")
		c.AX, c.DX = b.rw(v.scrollPos), b.rw(v.scrollPosHi)
		p := uint32(c.DX)<<16 | uint32(c.AX)
		if b.rb(v.screenMode) != 2 {
			if int32(p) < 0x29E000 {
				continue
			}
			p -= 0x29E000
		}
		if int32(p) >= 0x172000 {
			p -= 0x172000
			c.AX, c.DX = uint16(p), uint16(p>>16)
			break
		}
	}
	b.serveBall()
}

func (b *Ball) serveBall() {
	c, v := b.c, &b.v
	c.SI = v.playerRecords
	c.BX = uint16(b.rb(v.playerNumber)) << 1
	c.AX = b.rw(c.BX + c.SI)
	b.ww(v.playerRecord, c.AX)
	b.wb(v.ballHeld, 0)
	// the original's serve: a pause, the serve jingle (music 3), the
	// ball's sound (effect 5), the music that waits for the plunger
	// (music 1), the panel text for 46h frames; then the ball
	serveFrame := -1
	if b.QuickServe {
		b.wb(v.musicRequest, 3)
		serveFrame = 0
	} else {
		b.waitFrames(0x69)
		b.wb(v.musicRequest, 3)
		b.waitFrames(0xB4)
		b.wb(v.effectRequest, 5)
		b.waitFrames(0x2D)
		b.wb(v.musicRequest, 1)
		b.ww(v.tallyTimer, 0x46)
		for {
			b.call("serve_panel_text")
			b.call("light_update")
			b.ww(v.tallyTimer, b.rw(v.tallyTimer)-1)
			if b.rw(v.tallyTimer) == 0 {
				break
			}
		}
		b.waitFrames(0x0F)
	}
	b.ballSpriteOn(true)
	// the original keeps the flippers still until the ball leaves the
	// lane; the quick serve gives them to the player at once
	if !b.QuickServe {
		b.wb(v.flippersOff, 0xFF)
	}
	b.call("ball_frame")
	for {
		// the quick serve: the jingle's sound and music on its own time,
		// while the player has the ball
		if serveFrame >= 0 {
			switch serveFrame {
			case 0xB4:
				b.wb(v.effectRequest, 5)
			case 0xB4 + 0x2D:
				b.wb(v.musicRequest, 1)
			}
			serveFrame++
		}
		b.ww(v.tickCounter, b.rw(v.tickCounter)+1)
		for _, r := range []string{"scroll_follow_ball", "ball_frame", "plunger_update", "light_update", "check_tilt"} {
			b.call(r)
		}
		b.wb(v.nudgeCount, 0)
		b.call("serve_panel_text")
		b.call("scroll_update")
		if b.escPressed() {
			b.call("clear_keyboard_state")
			b.wb(v.musicAll, 0)
			b.ww(v.gameState, 2)
			b.ballSpriteOn(false)
			return
		}
		c.AX = b.rw(v.plungerExitX)
		if int16(b.rw(v.screenX)-c.AX) < 0 {
			break
		}
	}
	b.wb(v.extraBalls, 0)
	b.wb(v.musicRequest, 0)
	b.ww(v.gameState, 5)
	b.wb(v.flippersOff, 0)
}

// servePanelText draws the panel text while a ball waits in the plunger
// lane: the ball number and the player digits with the current player
// blinking; "player n" blinking after an extra ball or a lock release.
func (b *Ball) servePanelText() {
	c, v := b.c, &b.v
	digit := func(di uint16) {
		c.DI = di
		c.SetDL(b.rb(v.playerNumber) + 0x31)
		b.wb(c.DI+0x13, c.DL())
	}
	blink := func(text func()) {
		c.DI = v.blankText
		if b.rb(v.serveBlink) != 0 {
			text()
		}
		b.wb(v.serveBlink, ^b.rb(v.serveBlink))
		b.call("show_text")
	}
	if b.rb(v.lockChanged) != 0 {
		blink(func() { digit(v.playerUpText) })
		return
	}
	c.DI = v.ballTextServe
	if b.rb(v.extraBalls) != 0 {
		blink(func() { digit(b.rw(v.serveMessage)) })
		return
	}
	c.SetDL(b.rb(v.ballsPlayed) + 0x31)
	b.wb(c.DI+0x0F, c.DL())
	c.SI = c.DI
	c.SetDL(b.rb(v.lastPlayer))
	for c.SetCL(0x31); ; {
		b.wb(c.SI, c.CL())
		c.SI++
		c.SetCL(c.CL() + 1)
		c.SetDL(c.DL() - 1)
		if int8(c.DL()) < 0 {
			break
		}
	}
	b.wb(v.serveBlinkTimer, b.rb(v.serveBlinkTimer)-1)
	if b.rb(v.serveBlinkTimer) == 0 {
		b.wb(v.serveBlink, ^b.rb(v.serveBlink))
		b.wb(v.serveBlinkTimer, 0x14)
	}
	if b.rb(v.serveBlink) != 0 {
		c.BX = uint16(b.rb(v.playerNumber))
		b.wb(c.BX+c.DI, 0x20)
	}
	b.call("show_text")
}

// stateLoadTable prepares the selected playfield with the display disabled,
// installs sound, then makes the table palette visible for attract mode.
func (b *Ball) stateLoadTable() {
	c, v := b.c, &b.v
	for _, name := range []string{"video_display_off", "load_table_files", "table_setup",
		"init_table_lamps", "index_flipper_shapes", "init_playfield", "video_display_off", "hiscore_texts"} {
		b.call(name)
	}
	b.wb(v.musicAll, 0)
	b.ww(v.gameState, 2)
	b.ww(v.videoCallback, b.names["flush_palette"])
	b.call("sound_driver_install")
	if !c.CF {
		b.call("sound_driver_init")
	}
	if c.CF {
		b.call("fatal_error_exit")
		return
	}
	c.AX = b.lampSeg
	c.ES = c.AX
	c.SI = b.rw(v.tablePaletteOffset)
	b.call("set_palette")
	b.call("video_display_on")
	b.ww(v.tableStartWord, 0x5208)
}

func (b *Ball) stateReload() { b.ww(b.v.gameState, 1) }

func (b *Ball) stateQuit() {
	b.call("save_hiscores")
	b.ww(b.v.gameState, 10)
}
