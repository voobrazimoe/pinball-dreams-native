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
