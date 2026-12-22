package port

// checkTilt counts nudges: more than 3 within 46h frames tilt the table
// (game state 9). A nudge pushes the ball (bounce_bias_y 320h for 4
// frames, then FF06h for 2 frames).
func (b *Ball) checkTilt() {
	c, v := b.c, &b.v
	w := b.rb(v.tiltWindow) - 1
	b.wb(v.tiltWindow, w)
	if int8(w) < 0 {
		b.wb(v.tiltWindow, 0x46)
		n := b.rb(v.nudgeCount)
		c.Sub8(n, 3, false)
		b.wb(v.nudgeCount, 0)
		if int8(n) > 3 {
			b.ww(v.gameState, 9)
			return
		}
	}
	switch b.rb(v.nudgePhase) {
	case 0:
		if !b.keyDown(v.keyNudge) {
			b.wb(v.nudgeKeyHeld, 0)
			return
		}
		if b.rb(v.nudgeKeyHeld) != 0 {
			return
		}
		b.ww(v.tickCounter, 0)
		b.wb(v.nudgeKeyHeld, 0xFF)
		b.wb(v.nudgePhase, 1)
		b.ww(v.biasY, 0x320)
		b.wb(v.nudgeCount, b.rb(v.nudgeCount)+1)
		return
	case 1:
		if int16(b.rw(v.tickCounter)) < 4 {
			return
		}
		b.wb(v.nudgePhase, 2)
		b.ww(v.tickCounter, 0)
		b.ww(v.biasY, 0xFF06)
	}
	if b.rb(v.nudgePhase) == 2 && int16(b.rw(v.tickCounter)) >= 2 {
		b.wb(v.nudgePhase, 0)
		b.ww(v.tickCounter, 0)
		b.ww(v.biasY, 0)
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
