package port

// plungerUpdate pulls the plunger while its key is down (up to 20h
// frames, the sprite moving down 1000h/65536 per frame) and lets it go
// when released (sound 7): a ball in the lane gets the pull times 8 as
// upward speed. The plunger's draw record follows the sprite.
func (b *Ball) plungerUpdate() {
	c, v := b.c, &b.v
	c.SI, c.DI = v.plungerSprite, v.ballSprite
	if b.Host != nil && b.Host.Pulling {
		b.holdPlunger(b.Host.Pull)
	} else if b.keyDown(v.keyPlunger) {
		if int16(b.rw(v.plungerPull)) < 0x20 {
			lo := uint32(b.rw(c.SI+6)) + 0x1000
			b.ww(c.SI+6, uint16(lo))
			b.wb(c.SI+8, b.rb(c.SI+8)+uint8(lo>>16))
			b.ww(v.plungerPull, b.rw(v.plungerPull)+1)
		}
	} else {
		c.AX = b.rw(v.plungerPull)
		b.ww(v.plungerPull, 0)
		if c.AX == 0 {
			return
		}
		b.wb(v.effectRequest, 7)
		c.SetCL(4)
		c.AX <<= 4
		w := b.rw(c.SI + 7)
		b.ww(c.SI+7, w-c.AX)
		b.wb(c.SI+9, b.rb(c.SI+9)-uint8(bit(w < c.AX)))
		c.DX = b.rw(v.startXHi) - 1
		if int16(b.rw(c.DI+4)) >= int16(c.DX) {
			c.DX = b.rw(v.startYHi)
			if int16(b.rw(c.DI+8)) >= int16(c.DX) {
				c.SetCL(3)
				c.AX <<= 3
				b.ww(v.ballDY, b.rw(v.ballDY)-c.AX)
			}
		}
	}
	c.AX, c.BX = pixels(b.rw(c.SI+8), b.rw(c.SI+6))
	b.ww(v.plungerDraw+4, c.AX)
	c.AX, c.BX = pixels(b.rw(c.SI+4), b.rw(c.SI+2))
	b.ww(v.plungerDraw+2, c.AX)
	b.wb(v.plungerDraw, b.rb(v.plungerDraw)|3)
}

// holdPlunger puts the plunger where a finger holds it, as many frames'
// pull of the key as target.
func (b *Ball) holdPlunger(target uint16) {
	v := &b.v
	target = min(target, 0x20)
	at := uint32(b.rb(v.plungerSprite+8))<<16 | uint32(b.rw(v.plungerSprite+6))
	at += (uint32(target) - uint32(b.rw(v.plungerPull))) * 0x1000
	b.ww(v.plungerSprite+6, uint16(at))
	b.wb(v.plungerSprite+8, uint8(at>>16))
	b.ww(v.plungerPull, target)
}

// pixels turns a sprite coordinate (hi word, and the fraction in the lo
// word's top byte) into pixels: the top 3 bits of the fraction shift
// into hi. It also returns BX as the original's shifts leave it.
func pixels(hi, lo uint16) (ax, bx uint16) {
	bh := uint8(lo >> 8)
	return hi<<3 | uint16(bh>>5), uint16(bh<<3)<<8 | lo&0xFF
}
