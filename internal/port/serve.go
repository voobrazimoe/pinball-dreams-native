package port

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
