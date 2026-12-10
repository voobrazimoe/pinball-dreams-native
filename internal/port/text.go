package port

// Panel text. Characters are drawn one at a time by draw_char (still
// translated: it writes the VGA planes) at column text_column. Texts end
// with FFh.

// drawChar draws DL at the current column and moves to the next one.
func (b *Ball) drawChar() {
	b.call("draw_char")
	b.wb(b.v.textColumn, b.rb(b.v.textColumn)+1)
}

// showText draws text DI from column 0. Registers are kept; ZF comes
// from mode_busy_flag.
func (b *Ball) showText() {
	c, v := b.c, &b.v
	save := b.regs()
	b.wb(v.textColumn, 0)
	for {
		c.SetDL(b.rb(c.DI))
		c.DI++
		if c.DL() == 0xFF {
			break
		}
		b.drawChar()
	}
	b.setRegs(save)
	c.Sub8(b.rb(v.modeBusy), 0, false)
}

// showScore draws n BCD bytes at bx (most significant last) from
// column col, blanking leading zeros; a zero score shows a single 0.
func (b *Ball) showScore(bx uint16, col uint8, n uint16) {
	c, v := b.c, &b.v
	c.BX = bx
	b.wb(v.textColumn, col)
	c.CX = n
	c.AX = 0
	digit := func(d uint8) {
		c.AX |= uint16(d) << 8
		if c.AH() == 0 {
			c.SetDL(' ')
		} else {
			c.SetDL(d + '0')
		}
		b.drawChar()
	}
	for ; c.CX != 0; c.CX-- {
		c.SI = c.CX - 1
		by := b.rb(c.BX + c.SI)
		c.SetAL(by & 0x0F)
		digit(by >> 4)
		digit(c.AL())
	}
	if b.rb(c.BX+c.SI)&0x0F == 0 {
		b.wb(v.textColumn, b.rb(v.textColumn)-1)
		c.SetDL('0')
		b.call("draw_char")
	}
}

func (b *Ball) showPlayerScore() { b.showScore(b.rw(b.v.playerRecord), 8, 6) }
func (b *Ball) showTotalScore()  { b.showScore(b.rw(b.v.playerRecord)+8, 10, 5) }
func (b *Ball) showTallyScore()  { b.showScore(b.v.tallyScore, 10, 5) }

// playMessage plays one frame of message record DI: +0 effects (1 scroll
// in, 4 blink, 8 stop at the text's end, 10h fade in), +1 started,
// +2 blinks, +3 blink frames, +4 text, +6 frames to stay. ZF is set
// (mode_done_flag) once the message is over; the current message is
// then cleared, unless it is an idle message.
func (b *Ball) playMessage()     { b.message(false) }
func (b *Ball) playIdleMessage() { b.message(true) }

func (b *Ball) message(idle bool) {
	c, v := b.c, &b.v
	save := b.regs()
	flag := uint8(0)
	if idle {
		flag = 0xFF
	}
	b.wb(v.msgIdle, flag)
	b.ww(v.msgChars, 0)
	c.SI = c.DI
	c.DI = b.rw(c.SI + 4)
	if b.rb(c.SI+1) == 0 {
		b.wb(v.textColumn, 0)
		b.wb(v.msgBlinkCount, 1)
		b.wb(v.modeScript, 0xFF)
		b.wb(v.msgBlinkReload, b.rb(c.SI+3))
		b.wb(v.msgBlinkTimes, b.rb(c.SI+2))
		b.ww(v.msgTime, b.rw(c.SI+6))
		b.ww(v.msgScroll, 0)
		b.wb(c.SI+1, 0xFF)
		b.wb(v.msgFade, 0x30)
	}
	done := b.messageStep()
	if done {
		if !idle {
			b.ww(v.currentMessage, 0)
			b.wb(v.modeScript, 0)
			b.ww(v.activeMode, 0)
		}
		b.setRegs(save)
		c.Sub8(b.rb(v.modeDone), 0, false)
		return
	}
	b.setRegs(save)
	c.Sub8(b.rb(v.modeBusy), 0, false)
}

// messageStep runs the effects of message SI with text DI and draws it;
// it reports whether the message is over.
func (b *Ball) messageStep() bool {
	c, v := b.c, &b.v
	b.ww(v.msgChars, 0x13)
	b.wb(v.textColumn, 0)
	fl := b.rb(c.SI)
	if fl&1 != 0 { // scroll in from the right
		c.CX = b.rw(v.msgScroll)
		b.ww(v.msgScroll, c.CX+1)
		c.CX >>= 3
		left := b.rw(v.msgTime) + b.rw(v.msgScroll)
		b.ww(v.triggerValue, left)
		if int16(left) < 0 {
			return true
		}
		c.CX -= 0x14
		if int16(c.CX) < 0 {
			c.CX = -c.CX
			n := b.rw(v.msgChars) - c.CX
			b.ww(v.msgChars, n)
			if int16(n) < 0 {
				return false
			}
			b.wb(v.textColumn, b.rb(v.textColumn)+c.CL())
		} else {
			c.DI += c.CX
			if b.rb(c.DI) == 0xFF {
				return true
			}
		}
	}
	if fl&4 != 0 { // blink
		n := b.rb(v.msgBlinkCount) - 1
		b.wb(v.msgBlinkCount, n)
		if n == 0 {
			b.wb(v.msgBlinkPhase, ^b.rb(v.msgBlinkPhase))
			b.wb(v.msgBlinkCount, b.rb(v.msgBlinkReload))
			t := b.rb(v.msgBlinkTimes) - 1
			b.wb(v.msgBlinkTimes, t)
			if t == 0 {
				return true
			}
		}
		if b.rb(v.msgBlinkPhase) != 0 {
			c.DI = v.blankText
		}
	}
	if fl&8 != 0 && b.rb(c.DI+0x12) == 0xFF {
		return true
	}
	if fl&0x10 != 0 { // fade in
		b.ww(v.msgFadeSrc, c.DI)
		c.DI = v.fadeText
		if over, ok := b.fadeStep(); ok {
			if over {
				return true
			}
		}
	}
	for {
		c.SetDL(b.rb(c.DI))
		c.DI++
		if c.DL() == 0xFF {
			return false
		}
		b.drawChar()
		n := b.rw(v.msgChars) - 1
		b.ww(v.msgChars, n)
		if n == 0xFFFF {
			return false
		}
	}
}

// fadeStep moves the fade-in on every msg_blink_reload frames: each
// character of the text shows at most the fade level, which rises by
// one. Once every character shows, the message counts down its time.
// ok is false while the frame only redraws; over is true when it ends.
func (b *Ball) fadeStep() (over, ok bool) {
	c, v := b.c, &b.v
	if b.rb(v.msgFade) <= 0x5A {
		n := b.rb(v.msgBlinkCount) - 1
		b.wb(v.msgBlinkCount, n)
		if n != 0 {
			return false, false
		}
		c.SetAL(b.rb(v.msgBlinkReload))
		b.wb(v.msgBlinkCount, c.AL())
		if c.AL() == 0 {
			return true, true
		}
		b.ww(v.msgFadeMore, 0)
		c.BP = v.fadeText
		c.SetCL(b.rb(v.msgFade))
		for {
			ch := b.rb(b.rw(v.msgFadeSrc))
			c.SetAL(ch)
			b.wb(v.triggerValue, ch)
			b.ww(v.msgFadeSrc, b.rw(v.msgFadeSrc)+1)
			if c.CL() <= ch {
				b.wb(v.triggerValue, c.CL())
				b.ww(v.msgFadeMore, 0xFFFF)
			}
			c.SetAL(b.rb(v.triggerValue))
			b.wb(c.BP, c.AL())
			c.BP++
			n := b.rw(v.msgChars) - 1
			b.ww(v.msgChars, n)
			if n == 0xFFFF {
				break
			}
		}
		b.wb(c.BP, 0xFF)
		c.BP++
		b.wb(v.msgFade, b.rb(v.msgFade)+1)
		if int8(b.rb(v.msgFadeMore)) < 0 {
			return false, false
		}
	}
	t := b.rw(v.msgTime) - 1
	b.ww(v.msgTime, t)
	return t == 0, t == 0
}

// regs and setRegs save and restore the general registers (pusha/popa).
type regs struct{ ax, bx, cx, dx, si, di, bp uint16 }

func (b *Ball) regs() regs {
	c := b.c
	return regs{c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP}
}

func (b *Ball) setRegs(r regs) {
	c := b.c
	c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP = r.ax, r.bx, r.cx, r.dx, r.si, r.di, r.bp
}
