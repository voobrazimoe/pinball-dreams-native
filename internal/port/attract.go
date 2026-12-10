package port

// The attract mode (game state 2) and the start of a new game.

// stateAttract (game state 2): the table is reset, then the attract
// mode runs (messages, scrolling, on table 0 the light tour) until F1-F8
// start a game for that many players, or Esc and a yes quit (state 0).
func (b *Ball) stateAttract() {
	c, v := b.c, &b.v
	b.ballSpriteOn(false)
	b.call("light_groups_clear_all")
	b.ww(v.scrollSpeed, 0)
	b.ww(v.scrollSpeedHi, 0)
	c.BX = v.layerLo
	b.call("build_collision_index")
	b.wb(v.detailLayer, 0x80)
	b.wb(v.attractLights, 0xFF)
	b.wb(v.quitRequest, 0)
	b.wb(v.attractTourOn, 0)
	b.wb(v.serveBlinkTimer, 1)
	b.wb(v.playerNumber, 0)
	b.wb(v.lastPlayer, 0xFF)
	b.wb(v.playerBit, 1)
	c.AX = b.rw(v.attractMessages)
	b.ww(v.attractMessagePtr, c.AX)
	c.AX = b.rw(v.attractTour)
	b.ww(v.attractTourPtr, c.AX)
	c.BX = b.rw(b.rw(v.attractMessagePtr))
	b.wb(c.BX+1, 0)
	b.wb(v.flippersOff, 0xFF)
	b.ballSpriteOn(false)
	for {
		for _, r := range []string{"attract_keys", "ball_frame", "flipper_sprites", "sprite_rects", "attract_step"} {
			b.call(r)
		}
		if b.rb(v.quitRequest) != 0 {
			b.call("confirm_quit")
			if c.CF {
				b.wb(v.musicAll, 0x80)
				b.call("sound_driver_unload")
				b.ww(v.gameState, 0)
				return
			}
		}
		if b.rb(v.lastPlayer) != 0xFF {
			break
		}
	}
	b.wb(v.attractScrollDown, 0)
	c.DI = v.blankText
	b.call("show_text")
	b.wb(v.musicRequest, 0x80)
	b.waitFrames(5)
	b.wb(v.musicRequest, 2)
	b.waitFrames(0x23)
	b.startGame()
}

// startGame scrolls the table down to the plunger lane, then starts a
// new game with its first ball (state 3). Game over enters it too, when
// a game is started during the high score display.
func (b *Ball) startGame() {
	c, v := b.c, &b.v
	for {
		b.call("light_update")
		b.ww(v.scrollSpeed, 0xC000)
		b.ww(v.scrollSpeedHi, 0)
		b.call("scroll_update")
		c.AX, c.DX = b.rw(v.scrollPos), b.rw(v.scrollPosHi)
		end := uint32(0x29E000)
		if b.rb(v.screenMode) == 2 {
			end = 0x172000
		}
		p := uint32(c.DX)<<16 | uint32(c.AX)
		c.AX, c.DX = uint16(p-end), uint16((p-end)>>16)
		if int32(p) >= int32(end) {
			break
		}
	}
	b.wb(v.attractTourOn, 0)
	b.wb(v.attractLights, 0)
	for i := 0; i < 4; i++ {
		b.call("light_update")
	}
	b.call("new_game")
	b.call("prepare_ball")
	b.ww(v.gameState, 3)
}

// attractKeys reads the attract mode keys: Esc asks to quit; F1-F8 set
// last_player to 0-7, which starts a game for that many players.
func (b *Ball) attractKeys() {
	c, v := b.c, &b.v
	c.BX = v.keyState
	for i, k := range []uint16{0x200, 0x807, 0x1007, 0x2007, 0x4007, 0x8007, 0x108, 0x208, 0x408} {
		c.AX = k
		c.SetAL(b.rb(c.BX + uint16(c.AL())))
		if c.AH()&c.AL() == 0 {
			continue
		}
		if i == 0 {
			b.wb(v.quitRequest, 0xFF)
		} else {
			b.wb(v.lastPlayer, uint8(i-1))
		}
		return
	}
}

// attractStep is one frame of the attract mode. On table 0 the light
// tour shows its entries in turn (message, light list, scroll position),
// with a pause of 10h frames between them; otherwise the attract messages
// play while the table scrolls up and down. After the last message the
// tour starts.
func (b *Ball) attractStep() {
	c, v := b.c, &b.v
	if b.rb(v.tableNumber) == 0 && b.rb(v.attractTourOn) != 0 {
		if b.rb(v.tourPause) != 0 {
			b.wb(v.tourPause, b.rb(v.tourPause)-1)
			b.call("tour_scroll")
			b.wb(v.attractLights, 0)
			b.call("light_update")
			b.wb(v.attractLights, 0xFF)
			return
		}
		c.BX = b.rw(v.attractTourPtr)
		c.DI = b.rw(c.BX)
		c.AX = b.rw(c.BX + 2)
		b.ww(v.attractLightList, c.AX)
		c.AX = b.rw(c.BX + 4)
		b.ww(v.tourScrollY, c.AX)
		b.call("play_idle_message")
		if c.ZF {
			c.AX = b.rw(c.BX + 6)
			if int16(c.AX) >= 0 {
				b.ww(v.attractTourPtr, b.rw(v.attractTourPtr)+6)
				b.call("light_groups_clear_all")
				b.wb(v.tourPause, 0x10)
				c.BX = b.rw(b.rw(v.attractTourPtr))
				b.wb(c.BX+1, 0)
				return
			}
			c.BP = b.rw(v.attractTour)
			b.ww(v.attractTourPtr, c.BP)
			b.wb(v.attractTourOn, 0)
			c.BX = b.rw(b.rw(v.attractTourPtr))
			b.wb(c.BX+1, 0)
		}
		b.call("tour_scroll")
		b.call("attract_lights_step")
		return
	}
	b.call("attract_scroll")
	b.call("light_update")
	c.BX = b.rw(v.attractMessagePtr)
	c.DI = b.rw(c.BX)
	b.call("play_idle_message")
	if !c.ZF {
		return
	}
	c.AX = b.rw(c.BX + 2)
	if int16(c.AX) < 0 {
		c.BP = b.rw(v.attractMessages)
		b.ww(v.attractMessagePtr, c.BP)
		b.wb(v.attractTourOn, 0xFF)
		b.call("light_groups_clear_all")
		b.wb(v.tourPause, 0x10)
	} else {
		b.ww(v.attractMessagePtr, b.rw(v.attractMessagePtr)+2)
	}
	c.BX = b.rw(b.rw(v.attractMessagePtr))
	b.wb(c.BX+1, 0)
}

// scrollBy moves the scroll position by d (32 bits).
func (b *Ball) scrollBy(d int32) {
	v := &b.v
	p := uint32(b.rw(v.scrollPosHi))<<16 | uint32(b.rw(v.scrollPos))
	p += uint32(d)
	b.ww(v.scrollPos, uint16(p))
	b.ww(v.scrollPosHi, uint16(p>>16))
}

// tourScroll scrolls a row toward the tour entry's position (in the
// short screen mode 7Eh rows less), then shows the scroll position.
func (b *Ball) tourScroll() {
	c, v := b.c, &b.v
	c.DX = b.rw(v.tourScrollY)
	if b.rb(v.screenMode) == 2 {
		c.CX = c.DX - 0x7E
		if int16(c.CX) >= 0 {
			c.DX = c.CX
		}
	}
	c.DX >>= 3
	if hi := b.rw(v.scrollPosHi); c.DX != hi {
		if int16(c.DX-hi) >= 0 {
			b.scrollBy(0x2000)
		} else {
			b.scrollBy(-0x2000)
		}
	}
	b.call("show_scroll")
}

// attractScroll scrolls the attract mode a row down the table to its end,
// then back up to the top, and shows the scroll position.
func (b *Ball) attractScroll() {
	v := &b.v
	hi := b.rw(v.scrollPosHi)
	if b.rb(v.attractScrollDown) == 0 {
		end := uint16(0x29)
		if b.rb(v.screenMode) == 2 {
			end = 0x17
		}
		if int16(hi-end) < 0 {
			b.scrollBy(0x2000)
			b.call("show_scroll")
			return
		}
	} else if hi != 0 {
		b.scrollBy(-0x2000)
		b.call("show_scroll")
		return
	}
	b.wb(v.attractScrollDown, ^b.rb(v.attractScrollDown))
	b.call("show_scroll")
}

// showScroll sets the screen start to the scroll row (shaken by the
// nudge) and waits for the frame.
func (b *Ball) showScroll() {
	c, v := b.c, &b.v
	c.AX = b.scrollRow()*0x50 + 0x780
	c.DX = 0x780
	switch b.rb(v.nudgePhase) {
	case 1:
		c.AX += 0x50
	case 2:
		c.AX -= 0x50
	}
	b.ww(v.screenStart, c.AX)
	b.call("set_screen_start")
}

func (b *Ball) attractLightsStep() {
	b.call("light_animate")
	b.call("light_refresh_attract")
}

// lightRefreshAttract shows the lights of attract_light_list by their
// blink state alone, at most 10 lamps a frame.
func (b *Ball) lightRefreshAttract() {
	c, v := b.c, &b.v
	lamp := func(name string) {
		bx, cx, di := c.BX, c.CX, c.DI
		b.call(name)
		c.BX, c.CX, c.DI = bx, cx, di
	}
	c.DI = v.attractLightList
	c.CX = 10
	for {
		c.AX = b.rw(c.DI)
		c.DI += 2
		if int16(c.AX) < 0 {
			return
		}
		c.BX = c.AX
		c.AX = b.rw(c.BX)
		if c.AX == 0 {
			continue
		}
		for c.BX = c.AX; ; c.BX = b.rw(c.BX + 6) {
			c.SetDL(b.rb(c.BX + 2))
			c.SI = b.rw(c.BX + 4)
			if c.SI != 0 {
				if c.DL() != 0 {
					lamp("lamp_on_color")
				} else {
					lamp("copy_palette_entry")
				}
			}
			if c.CX--; c.CX == 0 {
				return
			}
			if b.rw(c.BX+6) == 0 {
				break
			}
		}
	}
}

const recordSize = 0x98

// newGame resets the 8 player records, the rules, the jackpot and the
// ball count for a new game; the random seeds come from the tick counter.
func (b *Ball) newGame() {
	c, v := b.c, &b.v
	b.ww(v.hole2, 0)
	b.ww(v.hole3, 0)
	b.call("reset_players")
	c.BX = v.ballTextServe
	for i := uint16(0); i < 8; i += 2 {
		b.ww(c.BX+i, 0x2020)
	}
	for i := uint16(0); i < 8; i += 2 {
		c.AX = b.rw(v.jackpotStart + i)
		b.ww(v.jackpot+i, c.AX)
		b.ww(v.shownScore+i, c.AX)
	}
	for i := uint16(0); i < 8; i++ {
		c.SI = v.playerRecordsData + i*recordSize
		b.call("clear_record_scores")
	}
	b.wb(v.playerBit, 1)
	b.ww(v.playerRecord, v.playerRecordsData)
	b.wb(v.playerNumber, 0)
	c.AX = b.rw(v.tickCounter)
	b.wb(v.randomSeedA, c.AL())
	c.SetAL(^c.AL())
	b.wb(v.randomSeedB, c.AL())
	c.SetAL(b.rb(v.options))
	b.wb(v.ballsLeft, c.AL())
	b.wb(v.ballsPerGame, c.AL())
	b.wb(v.extraBalls, 0)
	b.wb(v.ballsPlayed, 0)
	b.wb(v.quitRequest, 0)
	b.wb(v.lockChanged, 0)
}

func (b *Ball) clearRecordScores() {
	for i := uint16(0); i < 0x18; i += 2 {
		b.ww(b.c.SI+i, 0)
	}
}

// resetPlayers clears the shown lights of all 8 player records and
// resets the lights, modes and timers for a new game.
func (b *Ball) resetPlayers() {
	c, v := b.c, &b.v
	for i := uint16(0); i < 8; i++ {
		c.DI = v.playerRecordsData + i*recordSize
		b.call("clear_shown_lights")
	}
	for _, r := range []string{"light_groups_clear_all", "reset_modes_for_game", "clear_mode_timers", "table_game_start"} {
		b.call(r)
	}
}

// clearShownLights zeroes the shown-light words of record DI (rep stosw).
func (b *Ball) clearShownLights() {
	c := b.c
	c.DI += 0x18
	c.ES = c.DS
	c.AX = 0
	for c.CX = 0x40; c.CX != 0; c.CX-- {
		b.ww(c.DI, 0)
		c.DI += 2
	}
}

func (b *Ball) tableGameStart() {
	c, v := b.c, &b.v
	if b.rb(v.tableNumber) == 3 {
		c.BX = v.table3GameRecord
		b.wb(c.BX+0x22, 0xFF)
	}
}
