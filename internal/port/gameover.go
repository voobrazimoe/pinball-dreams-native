package port

// Game over (state 7) and the high score texts.

// stateGameOver (game state 7): each player enters a high score if they
// made one, then the final scores of the players are shown in turn
// with "game over" between them, four rounds, and the game goes back to
// the attract mode. F1-F8 start a new game right away; Esc asks to quit.
func (b *Ball) stateGameOver() {
	c, v := b.c, &b.v
	b.call("check_high_scores")
	b.call("hiscore_texts")
	if b.rb(v.newHighScore) == 0 {
		b.wb(v.musicRequest, 5)
	}
	b.wb(v.newHighScore, 0)
	b.call("light_groups_clear_all")
	b.wb(v.ballsPlayed, 0)
	b.wb(v.attractLights, 0xFF)
	b.ballSpriteOn(false)
	c.SetDL(b.rb(v.lastPlayer))
	b.wb(v.gameOverLast, c.DL())
	b.wb(v.lastPlayer, 0xFF)
	// show runs one frame loop of n frames; false when the state is left
	show := func(n uint16) (left bool) {
		b.ww(v.tallyTimer, n)
		for {
			for _, r := range []string{"attract_keys", "flipper_sprites", "light_update", "sprite_rects", "attract_scroll"} {
				b.call(r)
			}
			if b.rb(v.quitRequest) != 0 {
				b.call("confirm_quit")
				if c.CF {
					b.call("sound_driver_unload")
					b.ww(v.gameState, 0)
					return true
				}
			}
			if b.rb(v.lastPlayer) != 0xFF {
				b.ballSpriteOn(true)
				c.DI = v.blankText
				b.call("show_text")
				b.wb(v.musicRequest, 2)
				b.wb(v.attractLights, 0)
				b.startGame()
				return true
			}
			b.ww(v.tallyTimer, b.rw(v.tallyTimer)-1)
			if b.rw(v.tallyTimer) == 0 {
				return false
			}
		}
	}
	for b.ww(v.gameOverRounds, 4); ; {
		c.DX = uint16(b.rb(v.gameOverLast)) + 1
		for b.ww(v.gameOverPlayer, c.DX); ; {
			c.DX = b.rw(v.gameOverPlayer)
			c.BX = b.rw((c.DX-1)<<1 + v.playerRecords)
			b.ww(v.playerRecord, c.BX)
			c.DI = v.finalText
			c.SetDL(c.DL() + 0x30)
			b.wb(c.DI+7, c.DL())
			b.call("show_text")
			b.call("show_player_score")
			if show(0x46) {
				return
			}
			c.DI = b.rw(v.gameOverMessage)
			b.call("show_text")
			if show(0x11) {
				return
			}
			b.ww(v.gameOverPlayer, b.rw(v.gameOverPlayer)-1)
			if b.rw(v.gameOverPlayer) == 0 {
				break
			}
		}
		b.ww(v.gameOverRounds, b.rw(v.gameOverRounds)-1)
		if b.rw(v.gameOverRounds) == 0 {
			break
		}
	}
	b.ww(v.gameState, 2)
}

// checkHighScores runs the high score entry for each player, first to
// last.
func (b *Ball) checkHighScores() {
	c, v := b.c, &b.v
	b.wb(v.newHighScore, 0)
	c.BX = v.playerRecords
	c.CX = uint16(b.rb(v.lastPlayer)) + 1
	for {
		c.DX = uint16(b.rb(v.lastPlayer)) + 1 - c.CX
		c.SI = b.rw(c.BX + c.DX<<1)
		c.Add16(c.SI, 0, false)
		c.SetDL(c.Add8(c.DL(), 0x31, false))
		b.wb(v.hiscoreDigit, c.DL())
		b.call("enter_high_score")
		if c.CX--; c.CX == 0 {
			return
		}
	}
}

// hiscoreTexts writes the 4 high scores of this table (9-byte records:
// 3 initials and a 6-byte BCD score, high byte first) into their panel
// texts, leading zeros blank, a zero score as a single 0.
func (b *Ball) hiscoreTexts() {
	c, v := b.c, &b.v
	c.AX = c.DS
	c.ES = c.AX
	c.SetAL(b.rb(v.tableNumber))
	c.SetDL(0x24)
	c.AX = uint16(c.AL()) * uint16(c.DL())
	c.SI = v.hiscoreTable + c.AX
	for i := uint16(0); i < 4; i++ {
		c.DI = v.hiscoreText + i*0x15
		for c.CX = 3; c.CX != 0; c.CX-- {
			b.wb(c.DI, b.rb(c.SI))
			c.SI++
			c.DI++
		}
		c.DI += 2
		c.SetAH(0)
		for c.CX = 6; c.CX != 0; c.CX-- {
			c.SetAL(b.rb(c.SI))
			c.SetDL(c.AL() >> 4)
			c.SetAL(c.AL() & 0x0F)
			c.SetAH(c.AH() | c.DL())
			if c.AH() == 0 {
				c.SetDL(0x20)
			} else {
				c.SetDL(c.DL() + 0x30)
			}
			b.wb(c.DI, c.DL())
			c.DI++
			c.SetAH(c.AH() | c.AL())
			if c.AH() == 0 {
				c.SetAL(0x20)
			} else {
				c.SetAL(c.AL() + 0x30)
			}
			b.wb(c.DI, c.AL())
			c.DI++
			c.SI++
		}
		if b.rb(c.SI-1)&0x0F == 0 {
			b.wb(c.DI-1, 0x30)
		}
	}
}
