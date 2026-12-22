package port

// The table displays use four VGA planes. Preserve the selected register
// as well as the value: the remaining callers use the indexed ports.
const (
	seq      = 0x3c4
	graphics = 0x3ce
	crtc     = 0x3d4
	videoRAM = 0xa000
)

func (b *Ball) register(port uint16, index, value byte) {
	b.c.Out(port, index)
	b.c.Out(port+1, value)
}

func (b *Ball) changeRegister(port uint16, index, clearBits, setBits byte) byte {
	b.c.Out(port, index)
	value := b.c.In(port+1)&^clearBits | setBits
	b.c.Out(port+1, value)
	return value
}

func (b *Ball) planes(mask, read byte) {
	b.register(seq, 2, mask)
	b.register(graphics, 4, read)
}

func (b *Ball) setVideoMode13() {
	c := b.c
	c.AX = 0x13
	c.Int(0x10)
	// Unchain the planes and use byte addressing.
	b.changeRegister(graphics, 5, 0x10, 0)
	b.changeRegister(graphics, 6, 2, 0)
	b.changeRegister(seq, 4, 8, 4)
	b.erasePlane()
	b.changeRegister(crtc, 0x14, 0x40, 0)
	c.AX = uint16(b.changeRegister(crtc, 0x17, 0, 0x40))
	c.DX = crtc + 1
}

func (b *Ball) erasePlane() {
	c := b.c
	c.ES = videoRAM
	for i := range 65536 {
		c.WB(videoRAM, uint16(i), 0)
	}
	c.AX, c.DI, c.CX = 0, 0, 0
}

func (b *Ball) clearVideoMemory() {
	for plane := range byte(4) {
		b.planes(1<<plane, plane)
		b.erasePlane()
	}
	b.c.DX = 0x0410
}

func (b *Ball) setScreenStart() {
	c := b.c
	c.CX = b.rw(b.v.screenStart)
	b.register(crtc, 12, c.CH())
	b.register(crtc, 13, c.CL())
	c.AX, c.DX, c.IF = uint16(c.CL())<<8|13, crtc, true
	b.waitVsync()
}

func (b *Ball) setLineCompare() {
	b.waitVsync()
	c := b.c
	split := uint16(352)
	if b.rb(b.v.screenMode) == 2 {
		split = 326
	}
	b.register(crtc, 0x18, byte(split))
	// Overflow of the split line uses bits 4 and 6 of two other registers.
	hi := byte(split >> 8)
	b.changeRegister(crtc, 7, 0x10, (hi&1)<<4)
	last := b.changeRegister(crtc, 9, 0x40, (hi&2)<<5)
	c.AX, c.BX, c.DX = uint16(last)<<8|9, 0x10, crtc
	c.SetCL(4)
}

// waitVsync yields exactly once. With the driver installed the timer
// callback releases the wait. Otherwise the VGA status port alternates
// between retrace and active display.
func (b *Ball) waitVsync() {
	c := b.c
	addr := b.names["wait_vsync"]
	c.Hook(addr)
	if b.rb(b.v.soundDriverActive) != 0 {
		ax, ds := c.AX, c.DS
		c.DS = b.ds
		b.wb(b.v.soundTick, 0)
		for b.rb(b.v.soundTick) == 0 {
			c.Hook(addr + 0x13)
		}
		c.AX, c.DS = ax, ds
		return
	}
	c.DX = 0x3da
	for c.In(c.DX)&8 == 0 {
	}
	for c.In(c.DX)&8 != 0 {
	}
}

func (b *Ball) waitFrameCount() {
	c := b.c
	ax, cx, dx := c.AX, c.CX, c.DX
	for c.CX = ax; ; {
		b.waitVsync()
		c.CX--
		if c.CX == 0 {
			break
		}
	}
	c.AX, c.CX, c.DX = ax, cx, dx
}

// drawPanelGlyph paints a 16-segment score panel glyph. Each plane has its
// own list of pixel offsets per segment. Skip spans already in that color.
func (b *Ball) drawPanelGlyph() {
	c := b.c
	b.changeRegister(graphics, 5, 3, 0)
	glyph := uint16(0x1ab8)
	if c.DL() != ' ' {
		glyph += 16 * uint16(c.DL()-0x2f)
	}
	x := 4 * uint16(b.rb(b.v.textColumn))
	c.ES = videoRAM
	list := uint16(0x1900)
	for plane := range byte(4) {
		b.planes(1<<plane, plane)
		for i := range uint16(16) {
			count := c.RW(b.lampSeg, list)
			list += 2
			if count == 0 {
				continue
			}
			color := c.RB(b.lampSeg, glyph+i)
			if c.RB(videoRAM, x+c.RW(b.lampSeg, list+2)) == color {
				list += c.RW(b.lampSeg, list)
				continue
			}
			list += 2
			for range count {
				c.WB(videoRAM, x+c.RW(b.lampSeg, list), color)
				list += 2
			}
		}
	}
}

func (b *Ball) waitFrames(n uint16) {
	b.c.AX = n
	b.call("wait_frames")
}
