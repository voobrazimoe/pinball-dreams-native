package port

import "pinballdreams/internal/options"

// Keep the machine's file service as the single place for save overrides,
// read hooks and write isolation. A full table picture crosses several
// 64 KiB segments. Advance by 32 KiB in paragraphs after each full read.
func (b *Ball) readResource(pathSeg, path, seg, off uint16) bool {
	c := b.c
	saved, ds := b.regs(), c.DS
	defer func() { b.setRegs(saved); c.DS = ds }()
	c.DS, c.DX, c.AX = pathSeg, path, 0x3d00
	c.Int(0x21)
	if c.CF {
		return false
	}
	c.BX = c.AX
	const chunk = 0x8000
	for {
		c.DS, c.DX, c.CX = seg, off, chunk
		c.SetAH(0x3f)
		c.Int(0x21)
		if c.CF || c.AX != chunk {
			break
		}
		seg += chunk / 16
	}
	failed := c.CF
	c.SetAH(0x3e)
	c.Int(0x21)
	c.CF = c.CF || failed
	return !c.CF
}

func (b *Ball) loadFile() {
	c := b.c
	b.readResource(c.DS, c.DX, c.ES, c.DI)
}

func (b *Ball) saveFile() {
	c, v := b.c, &b.v
	c.DS, c.AX, c.CX = c.AX, 0x3c00, 0
	c.Int(0x21)
	if c.CF {
		return
	}
	c.BX = c.AX
	if v.fileHandle != 0 {
		b.ww(v.fileHandle, c.BX)
	}
	c.CX, c.DX = b.rw(v.writeSize), c.DI
	c.SetAH(0x40)
	c.Int(0x21)
	failed := c.CF
	c.SetAH(0x3e)
	c.Int(0x21)
	c.CF = c.CF || failed
}

const highScoreSize = 4 * 4 * 9 // four tables of four entries

func (b *Ball) loadHighScores() {
	v := &b.v
	if !b.readResource(b.ds, v.scorePath, b.ds, v.hiscoreTable) {
		for i := range uint16(highScoreSize) {
			b.wb(v.hiscoreTable+i, b.rb(v.scoreDefaults+i))
		}
	}
}

func (b *Ball) saveHighScores() {
	c, v := b.c, &b.v
	ax, ds, di := c.AX, c.DS, c.DI
	b.ww(v.writeSize, highScoreSize)
	c.AX, c.DX, c.DI = b.ds, v.scorePath, v.hiscoreTable
	b.saveFile()
	c.AX, c.DS, c.DI = ax, ds, di
}

func (b *Ball) loadOptions() {
	v := &b.v
	if !b.readResource(b.ds, v.optionsPath, b.ds, v.options) {
		for i, x := range options.Defaults {
			b.wb(v.options+uint16(i), x)
		}
		// The original initializes its last option as a word.
		b.wb(v.options+uint16(len(options.Defaults)), 0)
	}
	// The menu stores a selector. Gameplay needs the actual ball count.
	if b.rb(v.options) == 1 {
		b.wb(v.options, 3)
	} else {
		b.wb(v.options, 5)
	}
}

// Allocation is shared with the remaining table setup and cleanup code.
func (b *Ball) allocMemory() {
	c := b.c
	bx := c.BX
	c.BX = c.AX
	c.SetAH(0x48)
	c.Int(0x21)
	if c.CF {
		c.AX = c.BX
	} // largest available block
	c.BX = bx
}

func (b *Ball) freeMemory() {
	c := b.c
	ax, es := c.AX, c.ES
	c.ES = c.AX
	c.SetAH(0x49)
	c.Int(0x21)
	c.AX, c.ES = ax, es
}

func (b *Ball) loadTableFiles() {
	c, v := b.c, &b.v
	table := uint16(b.rb(v.tableNumber))
	// The three 13-byte name slots share the selected table extension.
	for i := range uint16(3) {
		x := b.rb(v.tableExtensions + 3*table + i)
		for slot := range uint16(3) {
			b.wb(v.tablePaths+13*slot+9+i, x)
		}
	}
	// Ignition has only the lower detail layer. All PD2 tables use both.
	if !b.readResource(b.ds, v.tablePaths, b.cells, 0x960) ||
		(table != 0 || b.dreams2) && !b.readResource(b.ds, v.tablePaths+13, b.cells, 0x47e0) {
		b.call("fatal_error_exit")
		return
	}
	c.AX = 0x2801 // 320 x 512 pixels plus one paragraph
	b.allocMemory()
	if c.CF {
		b.call("fatal_error_exit")
		return
	}
	b.ww(v.tableBuffer, c.AX)
	// TABLE2M is one character shorter, so its path starts one byte later.
	if !b.readResource(b.ds, v.tablePaths+27, c.AX, 0) {
		b.call("fatal_error_exit")
	}
}
