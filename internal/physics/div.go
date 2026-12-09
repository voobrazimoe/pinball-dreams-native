package physics

// udiv is the game's fixed-point division: |n| shifted left by shift bits,
// divided by |d|. It returns the low 16 bits of the quotient and the
// remainder, and the registers the original leaves behind.
type divResult struct {
	q, r, ax, dx uint16
	cf           bool // last bit shifted out of the quotient
}

func udiv(n, d uint16, shift uint8) divResult {
	if int16(n) < 0 {
		n = -n
	}
	if int16(d) >= 0 {
		d = -d // the loop adds the negated divisor
	}
	// the dividend: up to 8 high bits above n, then n, then one more bit
	var hi uint8
	for ; shift > 0; shift-- {
		hi = hi<<1 | uint8(n>>15)
		n <<= 1
	}
	cf := n>>15 != 0
	q := n << 1
	r := uint16(hi)
	var ax uint16
	for i := 0; i < 16; i++ {
		var in uint16
		if cf {
			in = 1
		}
		r = r<<1 | in // never overflows: r stays below |d|*2
		ax = r + d
		ok := uint32(r)+uint32(d) > 0xFFFF
		if ok {
			r = ax
		}
		cf = q>>15 != 0
		q <<= 1
		if ok {
			q |= 1
		}
	}
	return divResult{q: q, r: r, ax: ax & 0xFF00, dx: d, cf: cf}
}

func (b *Ball) udiv16() {
	c := b.c
	res := udiv(c.BX, c.DX, c.CH())
	b.wb(b.v.divCount, 1)
	c.CX, c.BX, c.AX, c.DX, c.CF = res.q, res.r, res.ax, res.dx, res.cf
}

// sdiv is udiv with the sign of n*d.
func (b *Ball) sdiv(n, d uint16, shift uint8) uint16 {
	c := b.c
	res := udiv(n, d, shift)
	b.wb(b.v.divCount, 1)
	sign := (d ^ n) & 0x8000
	ax := (d^n)<<1 | boolBit(res.cf)
	q := res.q
	if sign != 0 {
		q = -q
	}
	c.CX, c.BX, c.AX, c.DX = q, res.r, ax, res.dx
	return q
}

func (b *Ball) sdiv16() { b.sdiv(b.c.BX, b.c.DX, b.c.CH()) }

func boolBit(v bool) uint16 {
	if v {
		return 1
	}
	return 0
}
