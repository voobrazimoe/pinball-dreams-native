package port

// holdAward grows the hold pool of the hold mode by its step every frame
// while the mode runs for the current player and the ball is in play;
// on table 3 (PD) the pool counts down instead and the mode stops when it
// runs out. The pool is shown on the panel unless a message of priority
// 64h or more is on. Otherwise the panel shows its messages.
func (b *Ball) holdAward() {
	c, v := b.c, &b.v
	if b.rw(v.activeMode) != 0 {
		return
	}
	if b.rb(v.ballHeld) != 0 {
		b.panelMessages()
		return
	}
	c.SetAL(b.rb(v.playerBit))
	c.BX = b.rw(v.holdMode)
	if b.rb(c.BX+0x22)&c.AL() == 0 {
		b.panelMessages()
		return
	}
	c.DI, c.BP = v.holdPool, v.holdStep
	if b.rb(v.tableNumber) != 3 {
		b.bcdAdd(c.DI, c.BP)
	} else {
		b.call("bcd_sub")
		if c.SF {
			b.wb(v.musicRequest, 0)
			c.SetAL(^b.rb(v.playerBit))
			b.wb(c.BX+0x22, b.rb(c.BX+0x22)&c.AL())
		}
	}
	if b.rb(v.messagePrio) >= 0x64 {
		b.panelMessages()
		return
	}
	b.ww(v.currentMessage, 0)
	b.wb(v.messagePrio, 0)
	c.DI = b.rw(v.holdMessage)
	b.call("show_text")
}

// panelMessages plays the current message; without one, the panel
// shows the player and the score for 348h frames and then the idle
// messages in turn.
func (b *Ball) panelMessages() {
	c, v := b.c, &b.v
	if c.DI = b.rw(v.currentMessage); c.DI != 0 {
		b.call("play_message")
		if c.ZF {
			b.ww(v.currentMessage, 0)
			b.wb(v.messagePrio, 0)
		}
		return
	}
	b.ww(v.currentMessage, 0)
	b.wb(v.messagePrio, 0)
	idle := true
	if t := b.rw(v.panelTimer); int16(t) >= 0 {
		t--
		b.ww(v.panelTimer, t)
		if int16(t) >= 0 {
			idle = false
		} else {
			c.AX = b.rw(v.idleMessages)
			b.ww(v.idlePtr, c.AX)
		}
	}
	if idle {
		c.DI = b.rw(b.rw(v.idlePtr))
		if c.DI != 0xFFFF {
			b.call("play_idle_message")
			if c.ZF {
				b.ww(v.idlePtr, b.rw(v.idlePtr)+2)
			}
			return
		}
		c.AX = b.rw(v.idleMessages)
		b.ww(v.idlePtr, c.AX)
		b.ww(v.panelTimer, 0x348)
	}
	// rewind the idle messages and show the player and the score
	for c.BX = b.rw(v.idleMessages); ; {
		c.DX = b.rw(c.BX)
		c.BX += 2
		if int16(c.DX) < 0 {
			break
		}
		c.BP = c.DX
		b.wb(c.BP+1, 0)
	}
	c.DI = v.playerText
	c.DX = c.DX&0xFF00 | uint16(b.rb(v.playerNumber)+'1')
	b.wb(c.DI+7, c.DL())
	b.call("show_text")
	b.call("show_player_score")
}
