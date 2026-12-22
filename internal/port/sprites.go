package port

import "image"

// The four draw records hold the ball, left and right flippers, and
// plunger. Horizontal coordinates in the compositor count VGA bytes
// (four pixels), vertical coordinates count rows.
const (
	spriteVisible = 1
	spriteMoved   = 2
	spriteDrawn   = 4
	spriteDone    = 64
	spriteClean   = 128
	workPlane     = 0xbb10
)

func (b *Ball) spriteBox(slot uint16) image.Rectangle {
	x, y := int(int16(b.rw(slot+2))), int(int16(b.rw(slot+4)))
	w, h := int(b.rw(slot+6)), int(b.rw(slot+8))
	return image.Rect(x>>2, y, (x+w+3)>>2, y+h)
}

func (b *Ball) savedBox(slot uint16) image.Rectangle {
	x, y := int(int16(b.rw(slot+16))), int(int16(b.rw(slot+18)))
	return image.Rect(x, y, x+int(b.rw(slot+20)), y+int(b.rw(slot+22)))
}

func (b *Ball) spriteDamage(slot uint16) image.Rectangle {
	flags := b.rb(slot)
	area := b.spriteBox(slot)
	if flags&spriteDrawn != 0 {
		old := b.savedBox(slot)
		area = image.Rect(min(area.Min.X, old.Min.X), min(area.Min.Y, old.Min.Y), max(area.Max.X, old.Max.X), max(area.Max.Y, old.Max.Y))
	}
	if flags&(spriteVisible|spriteDrawn) == 0 || flags&(spriteMoved|spriteDrawn) == 0 ||
		area.Max.X < 0 || area.Min.X >= planeStride || area.Max.Y < 0 || area.Min.Y >= fieldHeight {
		flags = flags&0x79 | spriteDone
		area = image.Rectangle{}
	} else {
		flags &^= spriteDone | spriteClean
		if flags&spriteMoved == 0 {
			flags |= spriteClean
		}
	}
	b.wb(slot, flags)
	b.ww(slot+24, uint16(area.Min.X))
	b.ww(slot+26, uint16(area.Max.X))
	b.ww(slot+28, uint16(area.Min.Y))
	b.ww(slot+30, uint16(area.Max.Y))
	return area
}

// A moved sprite can expose stationary sprites and join several dirty
// regions. Grow each group until no new sprite intersects it. Composite
// in descending slot order so the ball is last.
func (b *Ball) spriteRects() {
	first := b.v.spriteFlags
	var boxes [4]image.Rectangle
	for i := range boxes {
		boxes[i] = b.spriteDamage(first + uint16(i)*32)
	}
	for i, area := range boxes {
		slot := first + uint16(i)*32
		if b.rb(slot)&(spriteClean|spriteDone) != 0 {
			continue
		}
		b.wb(slot, b.rb(slot)|spriteDone)
		group := 1 << i
		for {
			before := group
			for j, box := range boxes {
				s := first + uint16(j)*32
				if b.rb(s)&spriteDone == 0 && area.Overlaps(box) {
					b.wb(s, b.rb(s)|spriteDone)
					group |= 1 << j
					area = area.Union(box)
					break
				}
			}
			if before == group {
				break
			}
		}
		var slots [4]uint16
		n := 0
		for j := 3; j >= 0; j-- {
			if group&(1<<j) != 0 {
				slots[n] = first + uint16(j)*32
				n++
			}
		}
		b.composeGroup(area, slots[:n])
	}
	b.changeRegister(graphics, 5, 3, 0)
}

func (b *Ball) copyPlanesMode() {
	b.register(seq, 2, 15)
	b.changeRegister(graphics, 5, 3, 1)
}

// In VGA write mode 1 the read fills four latches. The write copies
// them all, independently of the selected read plane.
func (b *Ball) copyRows(dst, src, dp, sp, w, h int) {
	c := b.c
	for range h {
		for x := range w {
			c.WB(videoRAM, uint16(dst+x), c.RB(videoRAM, uint16(src+x)))
		}
		dst += dp
		src += sp
	}
}

func (b *Ball) composeGroup(area image.Rectangle, slots []uint16) {
	// Preserve the work record and ordered list used by the table's display.
	first := b.v.spriteFlags
	b.ww(first-24, uint16(area.Min.X))
	b.ww(first-22, uint16(area.Min.Y))
	b.ww(first-20, uint16(area.Dx()))
	b.ww(first-18, uint16(area.Dy()))
	b.ww(first-14, first-8+2*uint16(len(slots)))
	for i, s := range slots {
		b.ww(first-8+2*uint16(i), s-first)
	}
	b.copyPlanesMode()
	if area.Min.Y < 0 {
		return
	}
	base := playfieldBase + area.Min.Y*planeStride
	height := min(fieldHeight, area.Max.Y) - area.Min.Y
	stride := area.Dx()
	b.ww(first-12, uint16(base))
	b.ww(first-10, uint16(height))
	screen := base + area.Min.X
	b.copyRows(workPlane, screen, stride, planeStride, stride, height)
	// Remove every old image before saving any new backgrounds.
	for _, slot := range slots {
		if b.rb(slot)&spriteDrawn == 0 {
			continue
		}
		box := b.savedBox(slot).Sub(area.Min)
		if box.Min.X >= 0 && box.Min.Y >= 0 {
			b.copyRows(workPlane+box.Min.Y*stride+box.Min.X, int(b.rw(slot+10)), stride, box.Dx(), box.Dx(), box.Dy())
		}
	}
	for _, slot := range slots {
		flags := b.rb(slot)
		next := flags &^ (spriteMoved | spriteDrawn)
		if flags&spriteVisible != 0 {
			next |= spriteDrawn
		}
		b.wb(slot, next)
		if flags&spriteMoved == 0 {
			continue
		}
		box := b.spriteBox(slot)
		b.ww(slot+16, uint16(box.Min.X))
		b.ww(slot+18, uint16(box.Min.Y))
		b.ww(slot+20, uint16(box.Dx()))
		b.ww(slot+22, uint16(box.Dy()))
		box = box.Sub(area.Min)
		if box.Min.X >= 0 && box.Min.Y >= 0 {
			b.copyRows(int(b.rw(slot+10)), workPlane+box.Min.Y*stride+box.Min.X, box.Dx(), stride, box.Dx(), box.Dy())
		}
	}
	for _, slot := range slots {
		if b.rb(slot)&spriteDrawn == 0 {
			continue
		}
		p := b.spriteBox(slot).Min.Sub(area.Min)
		if p.X < 0 || p.Y < 0 {
			continue
		}
		b.drawRuns(slot, workPlane+p.Y*stride+p.X, stride)
	}
	if b.rb(b.v.spriteTickFlag)&1 != 0 {
		b.wb(b.v.spriteTickFlag, 0)
		b.scrollUpdate()
	}
	b.copyPlanesMode()
	b.copyRows(screen, workPlane, planeStride, stride, stride, height)
}

func (b *Ball) drawRuns(slot uint16, dst, stride int) {
	c := b.c
	src, seg := b.rw(slot+12), b.rw(slot+14)
	if seg == 0 {
		// Precomposed flippers already live in all four VGA planes.
		b.copyPlanesMode()
		height := c.RB(videoRAM, src)
		src++
		for range height {
			skip, count := c.RB(videoRAM, src), c.RB(videoRAM, src+1)
			src += 2
			b.copyRows(dst+int(skip), int(src), 0, 0, int(count), 1)
			src += uint16(count)
			dst += stride
		}
		return
	}
	// Ball and plunger runs live in RAM. Rotate the first plane with the
	// pixel position and honor the background's priority threshold.
	b.changeRegister(graphics, 5, 3, 0)
	limit := b.rb(slot + 1)
	plane := b.rb(slot+2) & 3
	for range 4 {
		b.planes(1<<plane, plane)
		height := c.RB(seg, src)
		src++
		for row := range height {
			skip, count := c.RB(seg, src), c.RB(seg, src+1)
			src += 2
			at := uint16(dst + int(row)*stride + int(skip))
			for range count {
				if c.RB(videoRAM, at) < limit {
					c.WB(videoRAM, at, c.RB(seg, src))
				}
				at++
				src++
			}
		}
		plane = (plane + 1) & 3
		if plane == 0 {
			dst++
		}
	}
}

// ballSprite shows (on) or hides the ball sprite.
func (b *Ball) ballSpriteOn(on bool) {
	v := &b.v
	if on {
		b.ww(v.ballSprite, b.rw(v.ballSprite)|1)
		b.wb(v.spriteFlags, b.rb(v.spriteFlags)|3)
		return
	}
	b.ww(v.ballSprite, b.rw(v.ballSprite)&0xFFFE)
	b.wb(v.spriteFlags, b.rb(v.spriteFlags)&0xFE|2)
}
