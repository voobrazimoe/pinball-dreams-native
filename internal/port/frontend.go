package port

// Pause, the quit question and the high score entry. In PD.EXE the pause
// and the quit question wait for keys in a loop without frames, and the
// high score entry waits the same way for the sound driver to take its
// jingle. On DOS the timer interrupt and the keyboard interrupt end those
// loops; here nothing would, and the host would hang. As in the Fantasies
// frontend, the game keeps running frames while it waits: these ports
// wait a frame (wait_vsync) in each turn of those loops and otherwise do
// what the original does.

// keyDown reports a key_state bit through xlat, as the original tests do.
func (b *Ball) keyBit(k uint16) bool {
	c := b.c
	c.BX = b.v.keyState
	c.AX = k
	c.SetAL(b.rb(c.BX + uint16(c.AL())))
	return c.AH()&c.AL() != 0
}

func (b *Ball) soundVolume(cx uint16) {
	c := b.c
	c.SetAL(6)
	c.CX = cx
	c.Int(0x66)
}

// statePause (game state 8, entered by ball_frame on P): the music goes
// quiet and the pause text stays until a key is pressed; Esc asks to
// quit.
func (b *Ball) statePause() {
	c, v := b.c, &b.v
	b.call("clear_keyboard_state")
	b.soundVolume(1)
	for {
		c.DI = v.pauseText
		b.call("show_text")
		if b.keyBit(0x200) {
			b.call("confirm_quit")
			if c.CF {
				b.call("sound_driver_unload")
				b.ww(v.gameState, 0)
				return
			}
		}
		any := false
		for i := uint16(0); i < 16; i += 2 {
			if b.rw(v.keyState+i) != 0 {
				any = true
			}
		}
		if any {
			break
		}
		b.call("wait_vsync")
	}
	b.call("clear_keyboard_state")
	b.ww(v.gameState, 5)
	b.soundVolume(0x100)
}

// confirmQuit shows the quit question and waits for Y (CF set) or N (CF
// clear, the text is cleared and the quit request dropped).
func (b *Ball) confirmQuit() {
	c, v := b.c, &b.v
	c.DI = v.quitText
	b.call("show_text")
	for {
		if b.keyBit(0x2002) {
			b.call("clear_keyboard_state")
			c.CF = true
			return
		}
		if b.keyBit(0x206) {
			b.call("clear_keyboard_state")
			c.DI = v.blankText
			b.call("show_text")
			b.wb(v.quitRequest, 0)
			c.CF = false
			return
		}
		b.call("wait_vsync")
	}
}

// enterHighScore takes the score of player record SI (6 BCD bytes, low
// first) into entry_score (high first) and enters it in the high scores.
func (b *Ball) enterHighScore() {
	c, v := b.c, &b.v
	ax, bx, cx, si, di, ds, es := c.AX, c.BX, c.CX, c.SI, c.DI, c.DS, c.ES
	c.ES = c.DS
	c.DI = v.entryScore + 5
	for c.CX = 3; c.CX != 0; c.CX-- {
		c.BX = b.rw(c.SI)
		b.wb(c.DI, c.BL())
		b.wb(c.DI-1, c.BH())
		c.SI += 2
		c.DI -= 2
	}
	b.call("insert_high_score")
	c.AX, c.BX, c.CX, c.SI, c.DI, c.DS, c.ES = ax, bx, cx, si, di, ds, es
}

// insertHighScore finds the rank of entry_score among the 4 high scores
// of this table (9-byte rows: 3 initials, 6 score bytes), moves the lower
// rows down, lets the player enter initials and writes the row. As in
// the original, beating the third score overwrites that row instead of
// moving it down, and an equal score does not count. The first high
// score of a game plays jingle 28h and waits for the driver to take it.
func (b *Ball) insertHighScore() {
	c, v := b.c, &b.v
	ax, bx, cx, ds, es, si, di := c.AX, c.BX, c.CX, c.DS, c.ES, c.SI, c.DI
	defer func() { c.AX, c.BX, c.CX, c.DS, c.ES, c.SI, c.DI = ax, bx, cx, ds, es, si, di }()
	c.ES = c.DS
	table := v.hiscoreTable + uint16(b.rb(v.tableNumber))*0x24
	c.SI = table + 3
	c.DI = v.entryScore
	higher := func() bool {
		b.call("compare_score")
		return c.CX == 1
	}
	switch {
	case higher():
		c.BX = 0
	case func() bool { c.SI += 9; return higher() }():
		c.BX = 1
	case func() bool { c.SI += 9; return higher() }():
		c.BX = 3
	default:
		c.BX = 3
		c.SI += 9
		b.call("compare_score")
		if c.CX == 2 {
			return
		}
	}
	if b.rb(v.newHighScore) == 0 {
		b.wb(v.musicRequest, 0x28)
		// the driver takes the request in its timer tick; without the
		// driver the original would wait forever
		for b.rb(v.musicRequest) != 0xFF && b.rb(v.soundDriverActive) != 0 {
			b.call("wait_vsync")
		}
		b.wb(v.newHighScore, ^b.rb(v.newHighScore))
	}
	b.c.WW(b.saveSeg, 3, 1)
	c.DX = 3 - c.BX
	c.CX = c.DX
	if c.CX != 0 {
		c.DX--
		// rows from the third up move one row down
		src := table + 2*9 + 8
		for ; c.CX != 0; c.CX-- {
			for i := uint16(0); i < 9; i++ {
				b.wb(src+9-i, b.rb(src-i))
			}
			src -= 9
		}
		c.DF = false
	}
	c.SI, c.DI = c.DI, c.SI
	b.call("enter_initials")
	row := c.DI - 3
	for i := uint16(0); i < 3; i++ {
		b.wb(row+i, b.rb(v.entryInitials+i))
	}
	for i := uint16(0); i < 6; i++ {
		b.wb(row+3+i, b.rb(c.SI+i))
	}
}

// compareScore compares the BCD scores at SI (high score) and DI (entry),
// high byte first: CX 1 when the entry is higher, else 2.
func (b *Ball) compareScore() {
	c := b.c
	for i := uint16(0); i < 6; i++ {
		e, h := b.rb(c.DI+i), b.rb(c.SI+i)
		c.Sub8(e, h, false)
		if e > h {
			c.CX = 1
			return
		}
		if e < h {
			break
		}
	}
	c.CX = 2
}

// enterInitials lets the player pick 3 initials: the flippers step
// through letter_set, the nudge key takes the letter shown, Esc leaves
// the initials blank. The letter blinks, 3 frames on and 3 off. As in
// the Fantasies port, a letter or digit typed on the keyboard is taken
// at once (not in PD.EXE; the flippers stay for gamepads).
func (b *Ball) enterInitials() {
	c, v := b.c, &b.v
	ax, bx, cx, ds, es, di, si := c.AX, c.BX, c.CX, c.DS, c.ES, c.DI, c.SI
	defer func() { c.AX, c.BX, c.CX, c.DS, c.ES, c.DI, c.SI = ax, bx, cx, ds, es, di, si }()
	c.DI = v.entryText
	b.call("show_text")
	b.wb(v.entryLetter, 0)
	b.wb(v.textColumn, 0x10)
	for {
		switch {
		case b.keyBit(0x200):
			b.call("clear_keyboard_state")
			for i := uint16(0); i < 3; i++ {
				b.wb(v.entryInitials+i, 0x20)
			}
			return
		case b.keyBit(b.rw(v.keyLeft)):
			l := int8(b.rb(v.entryLetter)) - 1
			if l < 0 {
				l = 0x24
			}
			b.wb(v.entryLetter, uint8(l))
		case b.keyBit(b.rw(v.keyRight)):
			l := int8(b.rb(v.entryLetter)) + 1
			if l > 0x24 {
				l = 0
			}
			b.wb(v.entryLetter, uint8(l))
		case b.typedLetter() || b.keyBit(b.rw(v.keyNudge)):
			b.call("clear_keyboard_state")
			c.DX = uint16(b.rb(v.letterSet + uint16(b.rb(v.entryLetter))))
			b.call("draw_char")
			col := b.rb(v.textColumn)
			b.wb(v.entryInitials+uint16(col)-0x10, c.DL())
			if int8(col) >= 0x12 {
				return
			}
			b.wb(v.textColumn, col+1)
			b.wb(v.entryLetter, 0)
		}
		c.SI = v.letterSet + uint16(b.rb(v.entryLetter))
		b.waitFrames(3)
		c.SetDL(b.rb(c.SI))
		b.call("draw_char")
		b.waitFrames(3)
		c.SetDL(0x20)
		b.call("draw_char")
	}
}

// clearKeyboardState waits until no key is down. The original waits in a
// loop without frames for the keyboard interrupt to see the keys go up;
// here a frame runs in each turn, so the host can release them.
func (b *Ball) clearKeyboardState() {
	c, v := b.c, &b.v
	for {
		up := true
		for i := uint16(0); i < 0x20; i++ {
			if b.rb(v.keyState+i) != 0 {
				up = false
				break
			}
		}
		if up {
			c.ZF = true
			return
		}
		b.call("wait_vsync")
	}
}

// scanLetters are the set 1 make codes of A-Z and 0-9.
var scanLetters = map[uint8]byte{
	0x1E: 'A', 0x30: 'B', 0x2E: 'C', 0x20: 'D', 0x12: 'E', 0x21: 'F', 0x22: 'G',
	0x23: 'H', 0x17: 'I', 0x24: 'J', 0x25: 'K', 0x26: 'L', 0x32: 'M', 0x31: 'N',
	0x18: 'O', 0x19: 'P', 0x10: 'Q', 0x13: 'R', 0x1F: 'S', 0x14: 'T', 0x16: 'U',
	0x2F: 'V', 0x11: 'W', 0x2D: 'X', 0x15: 'Y', 0x2C: 'Z',
	0x0B: '0', 0x02: '1', 0x03: '2', 0x04: '3', 0x05: '4', 0x06: '5',
	0x07: '6', 0x08: '7', 0x09: '8', 0x0A: '9',
}

// typedLetter reports a letter or digit key that is down and in
// letter_set, and makes it the letter shown.
func (b *Ball) typedLetter() bool {
	v := &b.v
	for code, ch := range scanLetters {
		if b.rb(v.keyState+uint16(code>>3))&(1<<(code&7)) == 0 {
			continue
		}
		for i := uint16(0); i <= 0x24; i++ {
			if b.rb(v.letterSet+i) == ch {
				b.wb(v.entryLetter, uint8(i))
				return true
			}
		}
	}
	return false
}
