package port

// The table setups only store the table's data pointers and numbers into
// DS and call the palette and layer routines. Their steps, in order, are
// listed in the hints files (`setup` lines, from tools/setuphints.py): the
// values are addresses and numbers of each EXE, the order is the code.

// runSetup runs the setup steps of table t (4: the common start).
func (b *Ball) runSetup(t uint16) {
	c := b.c
	for _, s := range b.setup {
		if s[0] != t {
			continue
		}
		switch s[1] {
		case 0:
			b.ww(s[2], s[3])
		case 1:
			c.SI = s[2]
		case 2:
			b.callAt(s[2])
		}
	}
}

// tableSetup sets up the sprite records, then the selected table, then
// copies the first frames of the flipper sprites.
func (b *Ball) tableSetup() {
	c, v := b.c, &b.v
	b.runSetup(4)
	for t := uint8(0); t < 4; t++ {
		c.Sub8(b.rb(v.tableNumber), t, false)
		if b.rb(v.tableNumber) == t {
			b.call("table_setup_" + string('0'+rune(t)))
		}
	}
	c.BX = b.rw(v.spriteFrames)
	for i, o := range []uint16{0, 4, 0x32, 0x36} {
		c.AX = b.rw(c.BX + o)
		dst := v.spriteFrameCopyA
		if i >= 2 {
			dst = v.spriteFrameCopyB
		}
		b.ww(dst+uint16(i&1)*2, c.AX)
	}
}
