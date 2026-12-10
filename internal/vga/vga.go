// Package vga is the part of a VGA card the game uses: four planes of
// video memory with latches and write modes 0-3, chain-4 (mode 13h) and
// unchained addressing, the CRTC start address, line compare (split
// screen), scan doubling and the DAC palette. Render turns the visible
// screen into RGBA pixels.
package vga

import "image"

type VGA struct {
	Planes [4][0x10000]byte
	latch  [4]byte

	seqIndex, gcIndex, crtcIndex, attrIndex uint8
	Seq                                     [8]uint8
	GC                                      [9]uint8
	CRTC                                    [0x19]uint8
	Attr                                    [0x15]uint8
	attrData                                bool

	DAC                 [256][3]uint8
	dacWrite, dacRead   uint8
	dacWriteC, dacReadC int

	retrace uint8
}

func New() *VGA {
	v := &VGA{}
	v.Mode13()
	return v
}

// Mode13 sets the registers int 10h AX=13h leaves: 320x200, chain-4,
// scan doubled, 400 scanlines.
func (v *VGA) Mode13() {
	v.Seq = [8]uint8{0x03, 0x01, 0x0F, 0x00, 0x0E}
	v.GC = [9]uint8{0, 0, 0, 0, 0, 0x40, 0x05, 0x0F, 0xFF}
	v.CRTC = [0x19]uint8{0x5F, 0x4F, 0x50, 0x82, 0x54, 0x80, 0xBF, 0x1F,
		0x00, 0x41, 0, 0, 0, 0, 0, 0, 0x9C, 0x8E, 0x8F, 0x28, 0x40, 0x96,
		0xB9, 0xA3, 0xFF}
	for i := range v.Planes {
		clear(v.Planes[i][:])
	}
}

func (v *VGA) chain4() bool { return v.Seq[4]&8 != 0 }

// Read is a CPU read of A000:off.
func (v *VGA) Read(off uint16) uint8 {
	if v.chain4() {
		return v.Planes[off&3][off>>2]
	}
	for p := range v.latch {
		v.latch[p] = v.Planes[p][off]
	}
	if v.GC[5]&8 != 0 { // read mode 1: color compare
		var r uint8 = 0xFF
		for p := 0; p < 4; p++ {
			if v.GC[7]>>p&1 == 0 {
				continue
			}
			want := uint8(0)
			if v.GC[2]>>p&1 != 0 {
				want = 0xFF
			}
			r &^= v.latch[p] ^ want
		}
		return r
	}
	return v.latch[v.GC[4]&3]
}

// Write is a CPU write of val to A000:off.
func (v *VGA) Write(off uint16, val uint8) {
	if v.chain4() {
		if v.Seq[2]>>(off&3)&1 != 0 {
			v.Planes[off&3][off>>2] = val
		}
		return
	}
	mask := v.Seq[2]
	mode := v.GC[5] & 3
	if rot := v.GC[3] & 7; rot != 0 && (mode == 0 || mode == 3) {
		val = val>>rot | val<<(8-rot)
	}
	bit := v.GC[8]
	for p := 0; p < 4; p++ {
		if mask>>p&1 == 0 {
			continue
		}
		var d uint8
		switch mode {
		case 1:
			v.Planes[p][off] = v.latch[p]
			continue
		case 0:
			d = val
			if v.GC[1]>>p&1 != 0 {
				d = 0
				if v.GC[0]>>p&1 != 0 {
					d = 0xFF
				}
			}
		case 2:
			if val>>p&1 != 0 {
				d = 0xFF
			}
		case 3:
			if v.GC[0]>>p&1 != 0 {
				d = 0xFF
			}
		}
		b := bit
		if mode == 3 {
			b &= val
		}
		switch v.GC[3] >> 3 & 3 {
		case 1:
			d &= v.latch[p]
		case 2:
			d |= v.latch[p]
		case 3:
			d ^= v.latch[p]
		}
		v.Planes[p][off] = d&b | v.latch[p]&^b
	}
}

// Out writes a VGA port.
func (v *VGA) Out(port uint16, val uint8) {
	switch port {
	case 0x3C4:
		v.seqIndex = val & 7
	case 0x3C5:
		v.Seq[v.seqIndex] = val
	case 0x3CE:
		v.gcIndex = val
	case 0x3CF:
		if int(v.gcIndex) < len(v.GC) {
			v.GC[v.gcIndex] = val
		}
	case 0x3D4:
		v.crtcIndex = val
	case 0x3D5:
		if int(v.crtcIndex) < len(v.CRTC) {
			v.CRTC[v.crtcIndex] = val
		}
	case 0x3C0:
		if !v.attrData {
			v.attrIndex = val & 0x1F
		} else if int(v.attrIndex) < len(v.Attr) {
			v.Attr[v.attrIndex] = val
		}
		v.attrData = !v.attrData
	case 0x3C7:
		v.dacRead, v.dacReadC = val, 0
	case 0x3C8:
		v.dacWrite, v.dacWriteC = val, 0
	case 0x3C9:
		v.DAC[v.dacWrite][v.dacWriteC] = val & 0x3F
		if v.dacWriteC++; v.dacWriteC == 3 {
			v.dacWriteC = 0
			v.dacWrite++
		}
	}
}

// In reads a VGA port.
func (v *VGA) In(port uint16) uint8 {
	switch port {
	case 0x3DA:
		v.attrData = false
		v.retrace ^= 9
		return v.retrace
	case 0x3C5:
		return v.Seq[v.seqIndex]
	case 0x3CF:
		if int(v.gcIndex) < len(v.GC) {
			return v.GC[v.gcIndex]
		}
	case 0x3D5:
		if int(v.crtcIndex) < len(v.CRTC) {
			return v.CRTC[v.crtcIndex]
		}
	case 0x3C1:
		if int(v.attrIndex) < len(v.Attr) {
			return v.Attr[v.attrIndex]
		}
	case 0x3C9:
		r := v.DAC[v.dacRead][v.dacReadC]
		if v.dacReadC++; v.dacReadC == 3 {
			v.dacReadC = 0
			v.dacRead++
		}
		return r
	}
	return 0
}

// Scanlines is the number of visible scanlines.
func (v *VGA) Scanlines() int {
	c := v.CRTC
	end := int(c[0x12]) | int(c[7]>>1&1)<<8 | int(c[7]>>6&1)<<9
	return end + 1
}

// Repeat is how many scanlines show each line of video memory: 2 when
// the 400-line mode doubles 200 lines, 1 for 400 or 350 real lines.
func (v *VGA) Repeat() int {
	r := int(v.CRTC[9]&0x1F) + 1
	if v.CRTC[9]&0x80 != 0 {
		r *= 2
	}
	return r
}

// Render draws the visible screen, one image row per scanline, 320
// pixels wide.
func (v *VGA) Render(img *image.RGBA) {
	lines := v.Scanlines()
	c := v.CRTC
	start := int(c[0x0C])<<8 | int(c[0x0D])
	pitch := int(c[0x13]) * 2
	repeat := int(c[9]&0x1F) + 1
	if c[9]&0x80 != 0 {
		repeat *= 2
	}
	compare := int(c[0x18]) | int(c[7]>>4&1)<<8 | int(c[9]>>6&1)<<9
	var pal [256][4]uint8
	for i, e := range v.DAC {
		pal[i] = [4]uint8{e[0]<<2 | e[0]>>4, e[1]<<2 | e[1]>>4, e[2]<<2 | e[2]>>4, 0xFF}
	}
	addr := start
	for y := 0; y < lines && y < img.Rect.Dy(); y++ {
		if y == compare+1 || (y == 0 && compare == 0) {
			addr = 0
		}
		row := img.Pix[y*img.Stride:]
		for x := 0; x < 320 && x < img.Rect.Dx(); x++ {
			a := uint16(addr + x>>2)
			copy(row[x*4:x*4+4], pal[v.Planes[x&3][a]][:])
		}
		if (y+1)%repeat == 0 {
			addr += pitch
		}
	}
}
