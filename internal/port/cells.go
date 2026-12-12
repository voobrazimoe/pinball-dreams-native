package port

// The collision layer is a list of cells per row. The row index (segment
// collision_index, offset 0) has 4 bytes per row: the offset of the row's
// first list, and the cell counts of its two lists. A list of n cells is
// three byte arrays, kinds, angles and x positions, and the offset points
// at the x positions; the second list follows the first's x positions.
// The kind's top bit marks the last cell of a run and is not part of it.

// cell is a collision cell found by lookup.
type cell struct {
	kind, angle uint8
}

// lookup finds the cell at x in row y of the list chosen by second, and
// leaves the registers the original's callers read.
func (b *Ball) lookup(y uint16, x uint8, second bool) (cell, bool) {
	c := b.c
	seg := b.cells
	row := y * 4
	off := c.RW(seg, row)
	n := c.RB(seg, row+2)
	dx := off
	if second {
		n1 := c.RB(seg, row+3)
		off += uint16(n) + 2*uint16(n1)
		n = n1
		dx = uint16(n1)
	}
	c.CF, c.SF, c.OF = false, false, false
	if n == 0 {
		c.AX, c.BX, c.DX = uint16(n), off, dx
		c.CX = c.CX & 0xFF
		c.ZF, c.PF = true, true
		return cell{}, false
	}
	for i := uint16(0); i < uint16(n); i++ {
		if c.RB(seg, off+i) == x {
			at := off + i - 2*uint16(n)
			found := cell{kind: c.RB(seg, at) & 0x7F, angle: c.RB(seg, at+uint16(n))}
			c.AX = uint16(found.kind)
			c.BX = at
			c.CX = uint16(n-uint8(i))<<8 | uint16(x)
			c.DX = uint16(found.angle)<<8 | uint16(-n)&0xFF
			c.CF, c.ZF = true, found.kind == 0
			c.PF = parity(found.kind)
			return found, true
		}
	}
	c.AX = uint16(c.RB(seg, off+uint16(n)-1) ^ x)
	c.BX = off + uint16(n)
	c.CX = uint16(x)
	c.DX = dx&0xFF00 | uint16(n)
	c.ZF, c.PF = true, true
	return cell{}, false
}

func (b *Ball) collisionLookup() {
	c := b.c
	b.lookup(c.DX, c.CL(), c.CH()&1 != 0)
}

func parity(v uint8) bool {
	v ^= v >> 4
	v ^= v >> 2
	v ^= v >> 1
	return v&1 == 0
}

// scanCollisionRun advances BX past the kinds, leaving the number of
// cells in AX. Empty runs have one marker and no angle or x arrays.
func (b *Ball) scanCollisionRun() {
	c := b.c
	first := c.RB(c.ES, c.BX)
	c.SetCL(first + 1)
	c.BX++
	if first == 0xff {
		c.AX = 0
		return
	}
	c.AX = 1
	for kind := first; kind&0x80 == 0; {
		if c.AX == 255 {
			panic("invalid collision run length")
		}
		kind = c.RB(c.ES, c.BX)
		c.BX++
		c.AX++
	}
}

// buildCollisionIndex switches to the selected layer and indexes both
// halves of each row. The first pointer skips the kinds and angles.
func (b *Ball) buildCollisionIndex() {
	c := b.c
	c.ES, c.BX = b.rw(c.BX+2), b.rw(c.BX)
	for row := range uint16(512) {
		dst := 4 * row
		b.scanCollisionRun()
		c.WW(c.ES, dst, c.BX+c.AX)
		c.WB(c.ES, dst+2, c.AL())
		c.BX += 2 * c.AX
		b.scanCollisionRun()
		c.WB(c.ES, dst+3, c.AL())
		c.BX += 2 * c.AX
	}
}
