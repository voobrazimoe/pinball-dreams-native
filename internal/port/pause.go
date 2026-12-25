package port

// Pause, the quit question and the high score entry. In PD.EXE the pause
// and the quit question wait for keys in a loop without frames, and the
// high score entry waits the same way for the sound driver to take its
// jingle. On DOS the timer interrupt and the keyboard interrupt end those
// loops; here nothing would, and the host would hang. As in the Fantasies
// frontend, the game keeps running frames while it waits: these ports
// wait a frame (wait_vsync) in each turn of those loops and otherwise do
// what the original does.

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
		// the original misses the extended keys (80h up): the right Ctrl
		// and Down, by default a flipper and the plunger
		codes := uint16(16)
		if b.QuickServe {
			codes = 32
		}
		any := false
		for i := uint16(0); i < codes; i += 2 {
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
	if b.Host != nil {
		b.Host.Question = true
		defer func() { b.Host.Question = false }()
	}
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
