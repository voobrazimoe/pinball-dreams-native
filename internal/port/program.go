package port

import "pinballdreams/internal/dos"

// startTable enters one table program. The engine provides the selection
// in the command tail and manages the transition back to the menu.
func (b *Ball) startTable() {
	c, v := b.c, &b.v
	c.DS, c.ES = b.ds, dos.PSP
	c.BX = 0x1a40
	if b.dreams2 {
		c.BX = 0x1a4a
	}
	c.SetAH(0x4a)
	c.Int(0x21)
	if c.CF {
		c.AX = 3
		c.Int(0x10)
		c.AX = 0x4c01
		c.Int(0x21)
		return
	}
	c.ES = b.ds
	c.BX = dos.PSP
	b.parseTable()
	if c.CF {
		b.fatalExit()
		return
	}
	table := c.BL()
	c.DF = false
	for i := v.workStart; i < v.flippersSeg; i++ {
		b.wb(i, 0)
	}
	c.AX = 0x13
	c.Int(0x10)
	b.installKeyboard()
	b.wb(v.musicAll, noRequest)
	b.wb(v.effectRequest, noRequest)
	b.wb(v.musicRequest, noRequest)
	b.wb(v.tableNumber, table)
	b.ww(v.videoCallback, b.names["idle_video_callback"])
	b.wb(v.gameRunning, 0)
	b.loadHighScores()
	b.clearKeyboardState()
	b.ww(v.gameState, 1)
	b.loadOptions()
	b.mainLoop()
}

// Only four table slots exist. Do not let a malformed command tail
// select a record past the last extension or module descriptor.
func (b *Ball) parseTable() {
	c := b.c
	c.CF = true
	for i := range uint16(c.RB(c.BX, 0x80)) {
		ch := c.RB(c.BX, 0x81+i)
		if ch == ' ' {
			continue
		}
		if ch >= '0' && ch <= '3' {
			c.SetAL(ch - '0')
			c.SetBL(c.AL())
			c.CF = false
		}
		return
	}
}

// Continue runs the table from its current state, in a restored machine.
func (b *Ball) Continue() { b.mainLoop() }

func (b *Ball) mainLoop() {
	for {
		state := b.rw(b.v.gameState) & 15
		if b.OnState != nil {
			b.OnState(state)
		}
		b.c.BX = b.rw(b.v.stateTable + 2*state)
		b.callAt(b.c.BX)
	}
}

func (b *Ball) fatalExit() {
	b.unloadSound()
	b.c.AX = 3
	b.c.Int(0x10)
	if b.dreams2 {
		b.c.AX = 210
		b.waitFrameCount()
	}
	b.exitProgram()
}

func (b *Ball) exitProgram() {
	b.restoreKeyboard()
	b.c.CX = 256 * 3
	b.fillPalette()
	b.clearVideoMemory()
	b.c.AX = 0x4c00
	b.c.Int(0x21)
}

// Slot 12 is present in the state table even though the supported games
// never select it during ordinary play. Show player one's twelve digits
// and wait for the message to finish before reloading.
func (b *Ball) unusedScoreState() {
	c, v := b.c, &b.v
	dst := b.rw(v.unusedScoreMessage+4) + 0x24
	for i := range uint16(6) {
		value := b.rb(v.playerRecordsData + 5 - i)
		b.wb(dst+2*i, '0'+(value>>4))
		b.wb(dst+2*i+1, '0'+(value&15))
	}
	b.ww(v.currentMessage, v.unusedScoreMessage)
	for b.rw(v.currentMessage) != 0 {
		b.waitVsync()
		b.holdAward()
	}
	c.DI = v.unusedScoreText
	b.showText()
	c.AX = 210
	b.waitFrameCount()
	b.unloadSound()
	b.ww(v.gameState, 11)
}

// stateLoadTable prepares the selected playfield with the display disabled,
// installs sound, then makes the table palette visible for attract mode.
func (b *Ball) stateLoadTable() {
	c, v := b.c, &b.v
	for _, name := range []string{"video_display_off", "load_table_files", "table_setup",
		"init_table_lamps", "index_flipper_shapes", "init_playfield", "video_display_off", "hiscore_texts"} {
		b.call(name)
	}
	b.wb(v.musicAll, 0)
	b.ww(v.gameState, 2)
	b.ww(v.videoCallback, b.names["flush_palette"])
	b.call("sound_driver_install")
	if !c.CF {
		b.call("sound_driver_init")
	}
	if c.CF {
		b.call("fatal_error_exit")
		return
	}
	c.AX = b.lampSeg
	c.ES = c.AX
	c.SI = b.rw(v.tablePaletteOffset)
	b.call("set_palette")
	b.call("video_display_on")
	b.ww(v.tableStartWord, 0x5208)
}

func (b *Ball) stateReload() { b.ww(b.v.gameState, 1) }

func (b *Ball) stateQuit() {
	b.call("save_hiscores")
	b.ww(b.v.gameState, 10)
}
