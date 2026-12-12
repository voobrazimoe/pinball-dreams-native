package port

// lampColor copies the lit (on) or unlit color of the lamp of palette
// record SI (+22h lamp index) into the lamp palette. Registers are kept,
// flags are those of the original's test of the record's flag 10h.
func (b *Ball) lampColor(on bool) {
	c, v := b.c, &b.v
	c.Logic16(b.rw(c.SI) & 0x10)
	i := b.rw(c.SI+0x22) * 3
	pal := b.rw(v.lampOffPalette)
	if on {
		pal = b.rw(v.lampOnPalette)
	}
	src, dst := pal+i, v.lampPalette+i
	b.ww(dst, c.RW(b.lampSeg, src))
	b.wb(dst+2, c.RB(b.lampSeg, src+2))
}

// resetLocks empties the lock holes and switches their lights' lock
// bits (2 and 4) off.
func (b *Ball) resetLocks() {
	c, v := b.c, &b.v
	for c.SI = b.rw(v.lockHoles); int16(b.rw(c.SI)) >= 0; c.SI += 6 {
		b.ww(c.SI+4, 0)
		if c.AX = b.rw(c.SI + 2); c.AX != 0 {
			c.DI = c.AX
			b.wb(c.DI, b.rb(c.DI)&0xEB)
		}
	}
}

func (b *Ball) writeColors(seg, off, count uint16) {
	for range int(count) * 3 {
		b.c.Out(0x3c9, b.c.RB(seg, off))
		off++
	}
}

func (b *Ball) flushPalette() {
	b.c.Out(0x3c8, 64)
	b.writeColors(b.ds, b.v.lampPalette, b.rw(b.v.paletteColors))
}

func (b *Ball) fillPalette() {
	dx := b.c.DX
	b.waitVsync()
	b.c.DX = dx
	b.c.Out(0x3c8, 0)
	for range b.c.CX {
		b.c.Out(0x3c9, 0)
	}
}

// The upper half of the DAC holds two copies of the playfield colors.
// The last two entries belong to the score panel.
func (b *Ball) setPalette() {
	c := b.c
	dx := c.DX
	b.waitVsync()
	c.DX = dx
	if b.fullPalette {
		c.Out(0x3c8, 0)
		b.writeColors(c.ES, c.SI, 256)
		c.SI += 256 * 3
		return
	}
	count := 64 + b.rw(b.v.paletteColors)
	c.BP = 128 - count
	c.Out(0x3c8, 0)
	b.writeColors(c.ES, c.SI, count)
	for range int(c.BP) * 3 {
		c.Out(0x3c9, 0)
	}
	b.writeColors(c.ES, c.SI, 64)
	b.writeColors(c.ES, c.SI, 64)
	c.SI += 64 * 3
	panel := [6]byte{20, 10, 5, 60, 30, 15}
	if b.rb(b.v.paletteMode) == 1 {
		panel = [6]byte{16, 16, 16, 63, 63, 63}
	}
	c.Out(0x3c8, 254)
	for _, v := range panel {
		c.Out(0x3c9, v)
	}
}

// Monochrome mode truncates each channel twice before adding the
// weighted contributions. A single rounded luminance differs visibly.
func (b *Ball) loadLampPalette() {
	v := &b.v
	if b.rb(v.paletteMode) != 1 {
		return
	}
	gray := func(off, n uint16) {
		for range n {
			var y int
			for i, w := range [...]int{30, 59, 11} {
				channel := int(b.c.RB(b.lampSeg, off+uint16(i)))
				y += (channel * 64 / 100) * w / 64
			}
			for i := range uint16(3) {
				b.c.WB(b.lampSeg, off+i, byte(y))
			}
			off += 3
		}
	}
	n := b.rw(v.paletteColors)
	gray(b.rw(v.lampOnPalette), n)
	gray(b.rw(v.lampOffPalette), n)
	gray(b.rw(v.tablePaletteOffset), 64)
}
