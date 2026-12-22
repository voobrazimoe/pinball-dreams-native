package port

// Light records: +0 flags (bit 1 random pick), +1 lit for each player
// (one bit per player), +3 flash phase, +6 next light of a lane chain.
// Lists of record pointers end with a negative word.

// modeTimers counts down the timers of the running modes (+26h); a
// timer that runs out switches the mode (+22h) off for the current
// player. A mode without a timer, or whose timer ran out, also switches
// off its light (+1Eh) for the player.
func (b *Ball) modeTimers() {
	c, v := b.c, &b.v
	for c.SI = b.rw(v.timedModes); ; {
		c.AX = b.rw(c.SI)
		c.SI += 2
		if int16(c.AX) < 0 {
			return
		}
		c.DI = c.AX
		if t := b.rw(c.DI + 0x26); t != 0 {
			b.ww(c.DI+0x26, t-1)
			if t-1 != 0 {
				continue
			}
			b.notPlayerBit()
			b.wb(c.DI+0x22, b.rb(c.DI+0x22)&c.DL())
		}
		c.AX = b.rw(c.DI + 0x1E)
		if c.AX != 0 {
			c.DI = c.AX
			b.notPlayerBit()
			b.wb(c.DI+1, b.rb(c.DI+1)&c.DL())
		}
	}
}

// notPlayerBit leaves the mask of the other players in DL.
func (b *Ball) notPlayerBit() {
	b.c.DX = b.c.DX&0xFF00 | uint16(^b.rb(b.v.playerBit))
}

// targetTimers counts down the timers (+0Eh) of the type 7 targets in
// the chains of every target rectangle.
func (b *Ball) targetTimers() {
	c, v := b.c, &b.v
	for c.SI = b.rw(v.rects[2]); ; c.SI += 0x0A {
		c.DX = b.rw(c.SI + 8)
		if int16(c.DX) < 0 {
			return
		}
		for c.DI = b.rw(c.DX); c.DI != 0 && b.rb(c.DI) == 7; c.DI = b.rw(c.DI + 4) {
			if t := b.rw(c.DI + 0x0E); t != 0 {
				b.ww(c.DI+0x0E, t-1)
			}
		}
	}
}

// rotateLaneLights moves the lit state of every lane chain one light
// back along the chain (the first light gets the last one's) when a
// flipper was pressed this frame.
func (b *Ball) rotateLaneLights() {
	c, v := b.c, &b.v
	if b.rb(v.flipperPressed) != 0 {
		for c.BX = b.rw(v.laneGroups); ; {
			c.DX = b.rw(c.BX)
			c.BX += 2
			if int16(c.DX) < 0 {
				break
			}
			c.SI = b.rw(c.DX)
			first := b.rb(c.SI + 1)
			c.DX = c.DX&0xFF00 | uint16(first)
			c.DI = c.SI
			for {
				c.CX = b.rw(c.DI + 6)
				if c.CX == 0 {
					break
				}
				c.DI = c.CX
				c.SetAL(b.rb(c.DI + 1))
				b.wb(c.SI+1, c.AL())
				c.SI = c.DI
			}
			b.wb(c.SI+1, first)
		}
	}
	b.wb(v.flipperPressed, 0)
}

// lightRandom picks an entry of the random-light list from the frame
// counter, marks it as the random pick and starts the flashing.
func (b *Ball) lightRandom() {
	c, v := b.c, &b.v
	c.CX = b.rw(v.tickCounter) & 7
outer:
	for {
		for c.BX = b.rw(v.randomLights); ; {
			c.DX = b.rw(c.BX)
			c.BX += 2
			if int16(c.DX) < 0 {
				continue outer
			}
			c.CX--
			if c.CX == 0 {
				break outer
			}
		}
	}
	c.BX = b.rw(c.DX + 2)
	b.wb(c.BX, b.rb(c.BX)|2)
	b.wb(c.BX+1, 0)
	b.wb(c.BX+3, 0)
	b.wb(v.randomFlash, 0xFF)
}

// randomLightFlash flashes the random lights while they run. When one
// of them gets lit, the pick pays the random-light award if it was that
// one, and the flashing stops.
func (b *Ball) randomLightFlash() {
	c, v := b.c, &b.v
	if b.rb(v.randomFlash) == 0 {
		return
	}
	for c.SI = b.rw(v.randomLights); ; {
		c.DX = b.rw(c.SI)
		c.SI += 2
		if int16(c.DX) < 0 {
			return
		}
		c.DI = c.DX
		c.BX = b.rw(c.DI + 2)
		b.wb(c.BX+3, ^b.rb(c.BX+3))
		if b.rb(c.BX+1) != 0 {
			break
		}
	}
	if b.rb(c.BX)&2 != 0 {
		c.SI = b.rw(b.rw(v.randomAward))
		b.fireAwardTrigger()
	}
	for c.SI = b.rw(v.randomLights); ; {
		c.DX = b.rw(c.SI)
		c.SI += 2
		if int16(c.DX) < 0 {
			break
		}
		c.DI = c.DX
		c.BX = b.rw(c.DI + 2)
		b.wb(c.BX, b.rb(c.BX)&0xFD)
		b.wb(c.BX+3, 0)
	}
	b.wb(v.randomFlash, 0)
}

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
