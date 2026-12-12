package port

// Flipper records: speed (word), angle (word, 0 down to 370h up), target
// frame (byte), drawn frame (byte).
const (
	flipperStep   = 0x37 // angle per frame
	flipperFrames = 16   // last frame
	flipperUp     = -9   // speed change per tick while the key is held
	flipperDown   = 6    // and while it is not
	flipperMaxUp  = -0x73
)

func (b *Ball) pressed(key uint16) bool {
	k := b.rw(key) // scancode, mask
	return b.rb(b.v.keyState+uint16(uint8(k)))&uint8(k>>8) != 0
}

// flippersAndGravity runs once per substep after the ball has moved:
// both flippers follow their keys, gravity is added and the spin decays.
func (b *Ball) flippersAndGravity() {
	v := &b.v
	on := b.rb(v.flippersOff) != 0xFF
	b.flipperUpdate(v.leftFlipper, on && b.pressed(v.keyLeft))
	b.flipperUpdate(v.rightFlipper, on && b.pressed(v.keyRight))
	b.call("flipper_sprites")
	gy := b.rw(v.gravityY)
	b.ww(v.ballDX, b.rw(v.ballDX)+b.rw(v.gravityX))
	b.ww(v.ballDY, b.rw(v.ballDY)+gy)
	spin := int16(b.rw(v.spin))
	c := b.c
	c.DX = 0xFFFF
	if spin < 0 {
		c.DX = 1
		spin++
	} else if spin > 0 {
		spin--
	}
	b.ww(v.spin, uint16(spin))
	c.AX, c.BX = gy, uint16(spin)
}

// flipperUpdate turns the flipper whose record is at rec. Held flippers
// speed up toward the top, free ones fall back, and both stop at the ends.
func (b *Ball) flipperUpdate(rec uint16, held bool) {
	v := &b.v
	speed := int8(b.rb(rec))
	if held {
		if b.rb(v.leftDrawn) == 0 && b.rb(v.rightDrawn) == 0 {
			b.wb(v.effectRequest, 3) // flipper sound
			b.wb(v.flipperPressed, b.rb(v.flipperPressed)|0x80)
		}
		speed += flipperUp
		if speed+0x73 < 0 { // the original's byte test also catches a fast fall
			speed = flipperMaxUp
		}
	} else {
		speed += flipperDown
	}
	angle := b.rw(rec+2) - uint16(int16(speed))
	b.ww(rec, uint16(int16(speed)))
	b.ww(rec+2, angle)
	frame := int16(b.sdiv(angle, flipperStep, 0))
	switch {
	case frame <= 0:
		frame = 0
		b.ww(rec+2, flipperStep)
		b.ww(rec, 0)
	case frame >= flipperFrames:
		frame = flipperFrames
		b.ww(rec+2, flipperStep*flipperFrames)
		b.ww(rec, 0)
	}
	b.wb(rec+4, uint8(frame))
	c := b.c
	c.AX, c.BX, c.CX, c.DX = 0, rec+2, uint16(frame), 0x10000-flipperStep
}

// flipperSprites maps 17 collision poses to five pictures per side.
func (b *Ball) flipperSprites() {
	c, v := b.c, &b.v
	for _, rec := range [...]uint16{v.leftFlipper, v.rightFlipper} {
		b.ww(rec+6, b.rw(rec+2))
	}
	c.SI, c.BX = 0x20, uint16(b.rb(v.leftDrawn)>>2)
	b.setSpriteFrame()
	c.SI, c.BX = 0x40, 5+uint16(b.rb(v.rightDrawn)>>2)
	b.setSpriteFrame()
}

func (b *Ball) setSpriteFrame() {
	c, v := b.c, &b.v
	slot := v.spriteFlags + c.SI
	c.DI = uint16(c.BL()) << 8
	c.AX = spriteBase + frameStride*uint16(c.BL())
	if b.rw(slot+12) == c.AX {
		return
	}
	b.ww(slot+12, c.AX)
	b.wb(slot, b.rb(slot)|2)
	c.DI = b.rw(v.spriteFrames) + 10*c.BX
	for off := uint16(2); off <= 8; off += 2 {
		c.AX = b.rw(c.DI + off)
		b.ww(slot+off, c.AX)
	}
}

// Each collision pose starts with a length that includes the length
// word itself. The collision tests want pointers to the following spans.
func (b *Ball) indexFlipperShapes() {
	c := b.c
	desc := b.v.flipperDescriptor
	c.ES, c.BX = b.rw(desc+2), b.rw(desc)
	c.AX = c.ES
	for i := range uint16(17) {
		c.CX = b.rw(c.BX)
		b.ww(b.v.flipperShapes+2*i, c.BX+2)
		c.BX += c.CX
	}
}
