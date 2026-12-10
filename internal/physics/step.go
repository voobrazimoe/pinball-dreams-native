package physics

// pixelStep is how many whole pixels a 1/1024 pixel position crosses when
// speed is added to it, and in which direction (+1 or -1).
func pixelStep(pos, speed uint16) (n, dir uint8) {
	d := int8(uint8((pos&0x3FF+speed)>>8)) >> 2
	if d < 0 {
		return uint8(-d), 0xFF
	}
	return uint8(d), 1
}

// stepDeltas works out the pixels the ball crosses in x and y during this
// substep. Callers read AH:AL = y pixels:y direction and CH = the pixels
// of both axes together.
func (b *Ball) stepDeltas() {
	v := &b.v
	b.wb(v.walk, 0)
	nx, dx := pixelStep(b.rw(v.ballX), b.rw(v.ballDX))
	ny, dy := pixelStep(b.rw(v.ballY), b.rw(v.ballDY))
	b.wb(v.stepX, nx)
	b.wb(v.dirX, dx)
	b.wb(v.stepY, ny)
	b.wb(v.dirY, dy)
	c := b.c
	c.AX = uint16(ny)<<8 | uint16(dy)
	c.CX = uint16(nx+ny)<<8 | c.CX&0xFF
}
