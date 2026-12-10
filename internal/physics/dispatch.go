package physics

// hitDispatch keeps the hit point (BX, DX) and runs the handler for the
// kind of the surface that was hit, from hit_handlers (kinds 0-7 by their
// low nibble; others have none). Both programs have bounce_and_restep in
// every slot.
func (b *Ball) hitDispatch() {
	v := &b.v
	c := b.c
	b.ww(v.hitX, c.BX)
	b.ww(v.hitY, c.DX)
	k := uint16(b.rb(v.cellKind) & 0xF)
	if k >= 8 {
		c.BX = k
		return
	}
	h := b.rw(v.hitHandlers + 2*k)
	c.BX = h
	if h == b.names["bounce_and_restep"] {
		b.bounceAndRestep()
		return
	}
	c.Push(0)
	c.Call(h)
	if c.Resume(0) {
		panic("physics: hit handler did not return")
	}
}

// bounceAndRestep bounces the ball and works out the pixels left in this
// substep for its new speed: no more than before.
func (b *Ball) bounceAndRestep() {
	v := &b.v
	c := b.c
	cl := c.CL()
	b.ballBounce()
	b.stepDeltas()
	c.CX = c.CX&0xFF00 | uint16(cl)
	left := min(b.rb(v.stepsLeft), c.CH())
	b.wb(v.stepsLeft, left)
	c.AX = c.AX&0xFF00 | uint16(left)
}
