package deluxe

import "encoding/binary"

func (m *menu) setScroll(row int) {
	a := row * 80
	m.VGA.CRTC[12], m.VGA.CRTC[13] = byte(a>>8), byte(a)
	binary.LittleEndian.PutUint16(m.data[scrollPos:], uint16(a))
}

func (m *menu) modeX() {
	v := m.VGA
	v.Mode13()
	v.Seq[4] = 6
	v.CRTC[0x14] = 0
	v.CRTC[0x17] = 0xe3
	m.setScroll(0)
}

func (m *menu) blit(start int, pixels []byte) {
	for i, b := range pixels {
		a := start + i
		m.VGA.Planes[a&3][a>>2] = b
	}
}

// A fade updates the DAC after each host tick. The last visible step
// is 31/32. The idle transition leaves the ticker's 16 colours alone.
func (m *menu) fade(p []byte, in bool, colors int, tick func()) {
	for i := range 32 {
		tick()
		step := 31 - i
		if in {
			step = i
		}
		for j := range colors {
			for k := range 3 {
				m.VGA.DAC[j][k] = byte(int(p[3*j+k]) * step / 32)
			}
		}
	}
}

func (m *menu) fadeCurrent() {
	var p [768]byte
	for i, rgb := range m.VGA.DAC {
		copy(p[3*i:], rgb[:])
	}
	m.fade(p[:], false, 256, m.NextFrame)
}

// Show the appropriate 16x16 four-plane sprite for exactly one host frame.
func (m *menu) pointer(sprite, pos int) {
	shape := m.data[0x8f9+sprite*256:]
	transparent := m.data[word(m.data, 0x7c+sprite*2)+18]
	var saved [256]byte
	for i := range saved {
		a := pos + i/16*320 + i%16
		p := &m.VGA.Planes[a&3][a>>2]
		saved[i] = *p
		if b := shape[i%4*64+i/16*4+i%16/4]; b != transparent {
			*p = b
		}
	}
	m.NextFrame()
	for i, b := range saved {
		a := pos + i/16*320 + i%16
		m.VGA.Planes[a&3][a>>2] = b
	}
}

func (m *menu) cursorPos(row int) int { return 320*(row+m.Mouse.Y) + min(304, m.Mouse.X/2) }
