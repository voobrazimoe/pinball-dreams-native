package port

// Mode records: +1 state (FEh keeps its light), +2/+3 message priorities
// (end, start), +4 end sound (effect, music), +16h per-mode routine,
// +18h light lit at the end, +1Ah end message, +1Ch start sound,
// +1Eh light lit at the start and cleared at the end, +20h start
// message, +23h flags (1 its routine runs every frame until it reports
// done, 2 restart the timer at the end, 4 at the start), +24h timer
// reload, +26h timer.
//
// The trigger queue holds pairs (start flag, mode record); one pair is
// taken off its end each frame.

// modeQueueUpdate runs the routine of the running mode, or else takes
// the last queued mode record and starts or ends it: sounds, lights,
// the score, the message and the timer.
func (b *Ball) modeQueueUpdate() {
	c, v := b.c, &b.v
	c.BP = b.rw(v.playerRecord)
	if b.rw(v.activeMode) != 0 {
		b.runActiveMode()
		return
	}
	c.BX = b.rw(v.queueEnd)
	if c.BX == v.triggerQueue {
		return
	}
	b.ww(v.queueEnd, c.BX-4)
	c.BX -= 2
	c.DI = b.rw(c.BX)
	c.BX -= 2
	c.CX = b.rw(c.BX)
	if c.CX != 0 {
		b.startMode()
		return
	}
	b.call("add_record_score")
	c.DX = b.rw(c.DI + 4)
	b.requestSound(c.DX)
	b.call("count_mode_progress")
	if l := b.rw(c.DI + 0x18); l != 0 {
		c.DX = c.DX&0xFF00 | uint16(b.rb(v.playerBit))
		c.SI = l
		b.wb(l+1, b.rb(l+1)|c.DL())
	}
	if l := b.rw(c.DI + 0x1E); l != 0 {
		c.DX = c.DX&0xFF00 | uint16(^b.rb(v.playerBit))
		c.SI = l
		b.wb(l+1, b.rb(l+1)&c.DL())
	}
	fl := b.rb(c.DI + 0x23)
	if fl&1 != 0 {
		b.ww(v.activeMode, c.DI)
		b.runActiveMode()
		return
	}
	if fl&2 != 0 {
		b.restartModeTimer()
	}
	if c.CX = b.rw(c.DI + 0x16); c.CX != 0 {
		c.BX = c.CX
		bx, si, di, bp := c.BX, c.SI, c.DI, c.BP
		b.callAt(c.BX)
		c.BX, c.SI, c.DI, c.BP = bx, si, di, bp
	}
	if c.CX = b.rw(c.DI + 0x1A); c.CX != 0 {
		b.showMessage(b.rb(c.DI + 2))
	}
}

// startMode starts mode record DI: start sound, start light, start
// message and maybe its timer.
func (b *Ball) startMode() {
	c, v := b.c, &b.v
	c.BX = b.rw(c.DI + 0x1C)
	b.requestSound(c.BX)
	if l := b.rw(c.DI + 0x1E); l != 0 && b.rb(c.DI+1) != 0xFE {
		c.DX = c.DX&0xFF00 | uint16(b.rb(v.playerBit))
		c.SI = l
		b.wb(l+1, b.rb(l+1)|c.DL())
	}
	if c.CX = b.rw(c.DI + 0x20); c.CX != 0 {
		b.showMessage(b.rb(c.DI + 3))
	}
	if b.rb(c.DI+0x23)&4 != 0 {
		b.restartModeTimer()
	}
}

// runActiveMode runs the routine of the running mode; once it reports
// done (ZF) or there is none, the mode stops.
func (b *Ball) runActiveMode() {
	c, v := b.c, &b.v
	c.DI = b.rw(v.activeMode)
	if c.CX = b.rw(c.DI + 0x16); c.CX != 0 {
		c.BX = c.CX
		b.callAt(c.BX)
		if !c.ZF {
			return
		}
	}
	b.wb(v.modeScript, 0)
	b.ww(v.activeMode, 0)
}

// requestSound asks for the effect (high byte) and the music track (low
// byte) of w; FFh asks for nothing.
func (b *Ball) requestSound(w uint16) {
	if hi := uint8(w >> 8); hi != 0xFF {
		b.wb(b.v.effectRequest, hi)
	}
	if lo := uint8(w); lo != 0xFF {
		b.wb(b.v.musicRequest, lo)
	}
}

// showMessage shows message CX unless a message of higher priority is
// showing; the message starts from its beginning.
func (b *Ball) showMessage(prio uint8) {
	c, v := b.c, &b.v
	c.SetAL(prio)
	if prio < b.rb(v.messagePrio) {
		return
	}
	b.wb(v.messagePrio, prio)
	b.ww(v.currentMessage, c.CX)
	c.BX = c.CX
	b.wb(c.BX+1, 0)
}

// restartModeTimer reloads the timer of mode record DI.
func (b *Ball) restartModeTimer() {
	c := b.c
	c.AX = b.rw(c.DI + 0x24)
	b.ww(c.DI+0x26, c.AX)
}
