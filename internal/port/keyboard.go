package port

// Hosts deliver keys directly through Machine.SetKey and SetBinding.
// Keep the vector and raw scancode entry points for the DOS interface.
func (b *Ball) installKeyboard() {
	c, v := b.c, b.v.keyboardVector
	ax, bx, ds, es := c.AX, c.BX, c.DS, c.ES
	c.AX = 0x3509
	c.Int(0x21)
	b.ww(v, c.BX)
	b.ww(v+2, c.ES)
	c.AX, c.DS, c.DX = 0x2509, c.CS, b.names["keyboard_interrupt_handler"]
	c.Int(0x21)
	c.AX, c.BX, c.DS, c.ES = ax, bx, ds, es
}

func (b *Ball) restoreKeyboard() {
	c, v := b.c, b.v.keyboardVector
	ax, ds, dx := c.AX, c.DS, c.DX
	c.AX, c.DS, c.DX = 0x2509, b.rw(v+2), b.rw(v)
	c.Int(0x21)
	c.AX, c.DS, c.DX = ax, ds, dx
}

func (b *Ball) keyboardInterrupt() {
	c := b.c
	defer c.Out(0x20, 0x20)
	raw := c.In(0x60)
	if raw == 0xe0 {
		b.extendedKey = true
		return
	}
	key := raw & 0x7f
	if b.extendedKey {
		b.extendedKey = false
		if key == 0x2a || key == 0x36 {
			return
		} // synthetic shifts
		key |= 0x80
	}
	off := b.v.keyState + uint16(key>>3)
	mask := byte(1) << (key & 7)
	if raw&0x80 == 0 {
		b.wb(off, b.rb(off)|mask)
	} else {
		b.wb(off, b.rb(off)&^mask)
	}
}
