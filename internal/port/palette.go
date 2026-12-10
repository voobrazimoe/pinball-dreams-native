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
