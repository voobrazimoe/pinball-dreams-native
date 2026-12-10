package port

// keyDown reports whether the key of key table entry at kv (scan index
// in the low byte, mask in the high byte) is down, like xlat and test.
func (b *Ball) keyDown(kv uint16) bool {
	c, v := b.c, &b.v
	c.BX = v.keyState
	c.AX = b.rw(kv)
	c.SetAL(b.rb(c.BX + uint16(c.AL())))
	return c.AH()&c.AL() != 0
}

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

// plungerUpdate pulls the plunger while its key is down (up to 20h
// frames, the sprite moving down 1000h/65536 per frame) and lets it go
// when released (sound 7): a ball in the lane gets the pull times 8 as
// upward speed. The plunger's draw record follows the sprite.
func (b *Ball) plungerUpdate() {
	c, v := b.c, &b.v
	c.SI, c.DI = v.plungerSprite, v.ballSprite
	if b.keyDown(v.keyPlunger) {
		if int16(b.rw(v.plungerPull)) < 0x20 {
			lo := uint32(b.rw(c.SI+6)) + 0x1000
			b.ww(c.SI+6, uint16(lo))
			b.wb(c.SI+8, b.rb(c.SI+8)+uint8(lo>>16))
			b.ww(v.plungerPull, b.rw(v.plungerPull)+1)
		}
	} else {
		c.AX = b.rw(v.plungerPull)
		b.ww(v.plungerPull, 0)
		if c.AX == 0 {
			return
		}
		b.wb(v.effectRequest, 7)
		c.SetCL(4)
		c.AX <<= 4
		w := b.rw(c.SI + 7)
		b.ww(c.SI+7, w-c.AX)
		b.wb(c.SI+9, b.rb(c.SI+9)-uint8(bit(w < c.AX)))
		c.DX = b.rw(v.plungerLaneY) - 1
		if int16(b.rw(c.DI+4)) >= int16(c.DX) {
			c.DX = b.rw(v.plungerLaneX)
			if int16(b.rw(c.DI+8)) >= int16(c.DX) {
				c.SetCL(3)
				c.AX <<= 3
				b.ww(v.ballDY, b.rw(v.ballDY)-c.AX)
			}
		}
	}
	c.AX, c.BX = pixels(b.rw(c.SI+8), b.rw(c.SI+6))
	b.ww(v.plungerDraw+4, c.AX)
	c.AX, c.BX = pixels(b.rw(c.SI+4), b.rw(c.SI+2))
	b.ww(v.plungerDraw+2, c.AX)
	b.wb(v.plungerDraw, b.rb(v.plungerDraw)|3)
}

// pixels turns a sprite coordinate (hi word, and the fraction in the lo
// word's top byte) into pixels: the top 3 bits of the fraction shift
// into hi. It also returns BX as the original's shifts leave it.
func pixels(hi, lo uint16) (ax, bx uint16) {
	bh := uint8(lo >> 8)
	return hi<<3 | uint16(bh>>5), uint16(bh<<3)<<8 | lo&0xFF
}
