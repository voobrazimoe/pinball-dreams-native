package port

const (
	playfieldBase = 0x780 // plane offset below the score panel
	planeStride   = 80
	fieldHeight   = 512
	spriteBase    = 0xa820
	frameStride   = 384
)

func (b *Ball) initLayerSprites() {
	c, v := b.c, &b.v
	seg := b.rw(v.flipperDescriptor + 2)
	for at := b.rw(v.flipperDescriptor); ; {
		size := c.RW(seg, at)
		if size == 0 {
			break
		}
		c.WW(seg, at+2, b.rw(v.layerColor))
		c.WW(seg, at+4, b.rw(c.SI))
		at += size
		c.SI += 2
	}
}

// PD has its own unlit palette. PD2 derives it from lit colors.
func (b *Ball) prepareLampPalette() {
	if !b.dreams2 {
		return
	}
	dst, src := b.rw(b.v.lampOffPalette), b.rw(b.v.lampOnPalette)
	for i := range uint16(64 * 3) {
		b.c.WB(b.lampSeg, dst+i, b.c.RB(b.lampSeg, src+i)>>1)
	}
}

func (b *Ball) initTableLamps() {
	v := &b.v
	n := b.rw(v.paletteColors)
	for i := range n {
		lamp := v.lampSprites + 38*i
		b.ww(lamp, 0)
		b.ww(lamp+34, i)
	}
	src := b.rw(v.lampOffPalette)
	for i := range n * 3 {
		b.wb(v.lampPalette+i, b.c.RB(b.lampSeg, src+i))
	}
}

func (b *Ball) tallVideoMode() {
	c := b.c
	c.AX = 0x13
	c.Int(0x10)
	b.register(seq, 4, 6)
	b.register(seq, 0, 1)
	c.Out(0x3c2, 0xa7)
	b.register(seq, 0, 3)
	b.changeRegister(crtc, 0x11, 0xf8, 0)
	// The two table programs use the same unchained 320x350 mode.
	// Set the timing and addressing directly so DOS imports can use it
	// even when the source has only the standard 200-line mode.
	for _, reg := range [...]struct{ index, value byte }{
		{0x00, 0x6b}, {0x01, 0x4f}, {0x02, 0x5a}, {0x03, 0x8e}, {0x04, 0x5b}, {0x05, 0x87},
		{0x06, 0xbf}, {0x07, 0x1f}, {0x09, 0x40}, {0x10, 0x83}, {0x11, 0xa5}, {0x12, 0x5d},
		{0x14, 0x0f}, {0x15, 0x63}, {0x16, 0xba}, {0x17, 0xe3},
	} {
		b.register(crtc, reg.index, reg.value)
	}
	c.Out(0x3c0, 0x30)
	c.Out(0x3c0, c.In(0x3c1)|0x20)
	c.DF, c.IF = false, true
}

func (b *Ball) splitPlayfield() {
	c := b.c
	for plane := range byte(4) {
		b.planes(1<<plane, 0)
		for i := range c.CX {
			src := int(i)*4 + int(plane)
			c.WB(videoRAM, c.DI+i, c.RB(c.AX+uint16(src>>16)*0x1000, uint16(src)))
		}
	}
}

func (b *Ball) initPlayfield() {
	c, v := b.c, &b.v
	b.register(graphics, 5, 0)
	if !b.dreams2 {
		c.CX = 768
		b.fillPalette()
		b.clearVideoMemory()
		b.call("video_display_off")
		b.waitVsync()
	}
	if b.rb(v.screenMode) == 2 {
		b.tallVideoMode()
	} else {
		b.setVideoMode13()
	}
	b.clearVideoMemory()
	c.CX = 768
	b.fillPalette()
	b.setLineCompare()
	c.AX, c.DI, c.CX = b.rw(v.tableBuffer), playfieldBase, planeStride*fieldHeight
	b.splitPlayfield()
	c.AX = 0x36c
	if b.dreams2 {
		c.AX = 0x3e9
	}
	b.allocMemory()
	if c.CF {
		b.fatalExit()
		return
	}
	b.ww(v.flippersSeg, c.AX)
	if !b.readResource(b.ds, v.flippersPath, c.AX, 0) {
		b.fatalExit()
		return
	}
	for i := range uint16(4) {
		flags := byte(3)
		if i == 0 {
			flags = 2
		}
		b.wb(v.spriteFlags+32*i, flags)
	}
	b.buildFlipperSprites()
	c.BX, c.SI = 0, 32
	b.setSpriteFrame()
	c.BX, c.SI = 5, 64
	b.setSpriteFrame()
	c.DI = v.blankText
	b.showText()
	b.ww(v.scrollSpeed, 0)
	b.ww(v.scrollSpeedHi, 0)
	b.ww(v.scrollPos, 0)
	b.ww(v.scrollPosHi, 50)
	b.scrollUpdate()
	b.spriteRects()
	for _, ptr := range []uint16{v.tableBuffer, v.flippersSeg} {
		c.AX = b.rw(ptr)
		b.freeMemory()
		if c.CF {
			b.fatalExit()
			return
		}
	}
}

// Each of the ten flipper masks overlays the playfield at its own
// position. Encode the result as one run per row on each VGA plane.
func (b *Ball) buildFlipperSprites() {
	c, v := b.c, &b.v
	masks, field := b.rw(v.flippersSeg), b.rw(v.tableBuffer)
	for i := range uint16(10) {
		rec := b.rw(v.spriteFrames) + 10*i
		x, y := b.rw(rec), b.rw(rec+4)
		mask := c.RW(masks, 2*i)
		width, height := c.RW(masks, mask), uint16(c.RB(masks, mask+2))
		left := x &^ 3
		right := (x + width + 3) &^ 3
		span := right - left
		for plane := range byte(4) {
			b.planes(1<<plane, plane)
			dst := uint16(spriteBase) + i*frameStride
			c.WB(videoRAM, dst, byte(height))
			dst++
			for row := range height {
				start := dst
				dst += 2
				var skip, count byte
				for col := uint16(0); col < span; col += 4 {
					// A transparent group of four occupies no space in the run.
					// Individual transparent pixels within a group retain the table.
					var px byte
					visible := false
					for sub := range uint16(4) {
						sx := left + col + sub - x
						if sx >= width {
							continue
						}
						color := c.RB(masks, mask+4+row*width+sx)
						if color > 0 && color < 128 {
							visible = true
						}
						if sub == uint16(plane) {
							px = color
						}
					}
					if !visible {
						if count == 0 {
							skip++
						}
						continue
					}
					if px == 0 {
						pos := int(y+row)*320 + int(left+col) + int(plane)
						px = c.RB(field+uint16(pos>>16)*0x1000, uint16(pos))
					}
					c.WB(videoRAM, dst, px&127)
					dst++
					count++
				}
				c.WW(videoRAM, start, uint16(skip)|uint16(count)<<8)
			}
		}
		b.ww(rec+2, left)
		b.ww(rec+6, span)
		b.ww(rec+8, height)
	}
}
