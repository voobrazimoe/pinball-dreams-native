package port

// The table scrolls under the panel. scroll_pos and scroll_speed are 32
// bits (low word, high word); the row at the top of the screen is
// pos >> 13.

// scrollRow is the top row of the screen.
func (b *Ball) scrollRow() uint16 {
	v := &b.v
	pos := uint32(b.rw(v.scrollPosHi))<<16 | uint32(b.rw(v.scrollPos))
	return uint16(pos>>13) & 0x1FF
}

// scrollFollowBall sets the scroll speed so the ball stays within 12h
// rows of row 37h of the screen: a quarter of the distance beyond that
// band, in rows per frame (scaled by 1/8 in the 32-bit speed).
func (b *Ball) scrollFollowBall() {
	c, v := b.c, &b.v
	c.AX = b.rw(v.screenY) - b.scrollRow()
	c.DX = 0
	c.AX -= 0x37
	switch {
	case c.AX == 0:
	case int16(c.AX) >= 0:
		if c.AX >= 0x12 {
			c.AX -= 0x12
			c.DX = uint16(int16(c.AX) >> 2)
		}
	default:
		if c.AX < 0x10000-0x12 {
			c.AX += 0x12
			c.DX = uint16(int16(c.AX) >> 2)
		}
	}
	speed := int32(int16(c.DX)) << 16 >> 3
	c.AX, c.DX = uint16(speed), uint16(speed>>16)
	b.ww(v.scrollSpeed, c.AX)
	b.ww(v.scrollSpeedHi, c.DX)
}

// scrollUpdate moves the scroll by its speed, keeps it on the table
// and sets the screen start (one row is 50h bytes, the table starts at
// 780h; a nudge shakes the screen by a row).
func (b *Ball) scrollUpdate() {
	c, v := b.c, &b.v
	c.DI, c.SI = v.scrollPos, v.scrollSpeed
	pos := uint32(b.rw(v.scrollPosHi))<<16 | uint32(b.rw(v.scrollPos))
	pos += uint32(b.rw(v.scrollSpeedHi))<<16 | uint32(b.rw(v.scrollSpeed))
	b.ww(v.scrollPos, uint16(pos))
	b.ww(v.scrollPosHi, uint16(pos>>16))
	hi := uint16(pos >> 16)
	switch {
	case int16(hi) < 0:
		b.ww(v.scrollPos, 0)
		b.ww(v.scrollPosHi, 0)
	case b.rb(v.screenMode) == 2:
		if hi >= 0x17 {
			b.ww(v.scrollPosHi, 0x17)
			b.ww(v.scrollPos, 0x2000)
		}
	default:
		if hi >= 0x2A {
			b.ww(v.scrollPosHi, 0x29)
			b.ww(v.scrollPos, 0xE000)
		}
	}
	c.AX = b.scrollRow()*0x50 + 0x780
	c.DX = 0x780
	switch b.rb(v.nudgePhase) {
	case 1:
		c.AX += 0x50
	case 2:
		c.AX -= 0x50
	}
	b.ww(v.screenStart, c.AX)
	b.call("set_screen_start")
}
