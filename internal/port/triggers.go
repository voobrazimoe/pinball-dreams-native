package port

// Triggers. A trigger record is either a list ("*" at +0: every entry
// fires) or a step trigger (+0 type, +2 one step counter per player,
// +0Ah step table): each firing takes the entry at the player's step and
// moves the step on (type 29h keeps it). Step entries FFFFh do nothing,
// FFFEh restart, FFFDh step back, FFFCh jump to the step in the next
// word. Entries: bit 14 a nested trigger, bit 15 a mode to start, else a
// mode to finish (type 1Eh modes only when running, 1Fh always).
// Modes are queued as (FFFFh start or 0 finish, record) for
// mode_queue_update.
//
// The registers are kept as the original leaves them, because nested
// triggers and the translated routines that call this read them back.

// fireAwardTrigger fires the trigger (+14h) of award record SI, if any.
func (b *Ball) fireAwardTrigger() {
	c := b.c
	c.BP = c.SI
	if c.BP == 0 {
		return
	}
	if c.AX = b.rw(c.BP + 0x14); c.AX == 0 {
		return
	}
	c.DI = c.AX
	b.fireTrigger()
}

// fireTrigger fires trigger DI for the current player.
func (b *Ball) fireTrigger() {
	c, v := b.c, &b.v
	c.SI = b.rw(v.queueEnd)
	b.ww(v.triggerUnused, 0)
	c.CX = 0
	b.ww(v.triggerValue, 0)
	c.DX = uint16(b.rb(v.playerNumber))
	b.ww(v.triggerPlayer, 0)
	c.SetAL(b.rb(v.playerBit))
	b.wb(v.triggerPlayer, c.AL())
	if b.rb(c.DI) == 0x2A {
		b.fireList()
		return
	}
	step := func() uint16 { return c.DI + c.DX + 2 }
	for {
		b.ww(v.triggerValue, 0)
		c.SetAL(c.Shl8(b.rb(step()), 1))
		b.wb(v.triggerValue, c.AL())
		c.CX = b.rw(c.DI + b.rw(v.triggerValue) + 0x0A)
		switch c.CX {
		case 0xFFFF:
			return
		case 0xFFFE:
			b.wb(step(), 0)
			continue
		case 0xFFFD:
			b.wb(step(), b.rb(step())-1)
			continue
		case 0xFFFC:
			c.AX = b.rw(c.DI + b.rw(v.triggerValue) + 0x0C)
			b.wb(step(), c.AL())
			continue
		}
		break
	}
	b.ww(v.triggerValue, 0)
	if b.rb(c.DI) != 0x29 {
		b.wb(step(), b.rb(step())+1)
	}
	switch {
	case b.testCX(0x4000):
		c.CX &^= 0x4000
		ax, bx, cx, dx, di, bp := c.AX, c.BX, c.CX, c.DX, c.DI, c.BP
		b.ww(v.queueEnd, c.SI)
		c.DI = c.CX
		b.fireTrigger()
		c.AX, c.BX, c.CX, c.DX, c.DI, c.BP = ax, bx, cx, dx, di, bp
		return
	case b.testCX(0x8000):
		c.CX &^= 0x8000
		b.ww(v.triggerValue, 0xFFFF)
		c.BX = c.CX
		c.SetAL(b.rb(v.triggerPlayer))
		b.wb(c.BX+0x22, b.rb(c.BX+0x22)|c.AL())
	default:
		c.BX = c.CX
		switch b.rb(c.BX) {
		case 0x1E:
			c.SetAL(b.rb(v.triggerPlayer))
			if b.rb(c.BX+0x22)&c.AL() == 0 {
				// not running: the step does not count
				b.wb(step(), b.rb(step())-1)
				return
			}
			if b.rb(c.BX+1) != 0xFE {
				b.wb(c.BX+0x22, b.rb(c.BX+0x22)&^c.AL())
			}
		case 0x1F:
		default:
			return
		}
	}
	c.AX = b.rw(v.triggerValue)
	b.queueMode(c.AX)
	b.ww(v.queueEnd, c.SI)
}

// fireList fires every entry of list trigger DI.
func (b *Ball) fireList() {
	c, v := b.c, &b.v
	c.DI += 2
	for {
		c.CX = b.rw(c.DI)
		c.DI += 2
		switch {
		case c.CX == 0xFFFF:
			b.ww(v.queueEnd, c.SI)
			return
		case b.testCX(0x4000):
			c.CX &^= 0x4000
			di := c.DI
			b.ww(v.queueEnd, c.SI)
			c.DI = c.CX
			b.fireTrigger()
			c.DI = di
		case b.testCX(0x8000):
			c.CX &^= 0x8000
			c.BX = c.CX
			c.SetAL(b.rb(v.triggerPlayer))
			b.wb(c.BX+0x22, b.rb(c.BX+0x22)|c.AL())
			if c.BX == b.rw(v.holdMode) {
				for i := uint16(0); i < 8; i += 2 {
					c.AX = b.rw(v.holdStart + i)
					b.ww(v.holdPool+i, c.AX)
				}
			}
			b.queueMode(0xFFFF)
		default:
			c.BX = c.CX
			if b.rb(c.BX) != 0x1F {
				c.SetAL(b.rb(v.triggerPlayer))
				if b.rb(c.BX+0x22)&c.AL() == 0 {
					continue
				}
				if b.rb(c.BX+1) != 0xFE {
					b.wb(c.BX+0x22, b.rb(c.BX+0x22)&^c.AL())
				}
			}
			b.queueMode(0)
		}
	}
}

// queueMode appends (start, mode BX) at SI.
func (b *Ball) queueMode(start uint16) {
	c := b.c
	b.ww(c.SI, start)
	c.SI += 2
	b.ww(c.SI, c.BX)
	c.SI += 2
}

// testCX tests CX against an entry bit; the original keeps the result
// in AH (lahf) across the masking, so AH holds the flags afterwards.
func (b *Ball) testCX(mask uint16) bool {
	c := b.c
	c.Logic16(c.CX & mask)
	c.SetAH(uint8(c.Flags()))
	return c.CX&mask != 0
}
