package deluxe

import (
	"bytes"
	"fmt"

	"pinballdreams/internal/assets"
)

func (m *menu) openSelector() error {
	m.centerPointer(172)
	pic := file(m.Dir, "SELECT.VGA")
	if len(pic) != 320*790 {
		return fmt.Errorf("invalid SELECT.VGA size %d", len(pic))
	}
	m.modeX()
	m.blit(12*320, pic)
	m.scores()
	m.NextFrame()
	v := m.VGA
	v.CRTC[9], v.CRTC[0x18] = 1, 0x78
	m.NextFrame()
	clear(v.DAC[:])
	m.setScroll(12)
	m.NextFrame()
	if m.Sound != nil {
		if path, err := assets.FindFile(m.Dir, "INTRO.MOD"); err == nil {
			if err = m.Sound.PlayModule(path); err != nil {
				return err
			}
		}
	}
	m.cursor = m.cursorPos(12)
	m.fade(m.data[0x2f9:], true, 256, m.selectorFrame)
	return nil
}

func (m *menu) selectorFrame() {
	next := m.cursorPos(word(m.data, scrollPos) / 80)
	m.pointer(1, m.cursor)
	m.cursor = next
	m.ticker.step(m)
}

func (m *menu) selectItem() int {
	row := 12
	for {
		if m.remaining == 0 {
			n := m.idle()
			m.remaining = 720
			if n != 0 {
				return n
			}
			row = 12
		}
		m.setScroll(row)
		m.selectorFrame()
		clicked, escape := m.input(2)
		if escape {
			return -1
		}
		m.remaining--
		if n := m.shortcut(); n != 0 {
			return n
		}
		switch y := m.Mouse.Y; {
		case y <= 16:
			row = max(12, row-1)
		case y >= 164:
			row = min(280, row+1)
		}
		if clicked {
			if i := hit(m.data[0xd4c:], m.Mouse.X/2, m.Mouse.Y+row-12); i >= 0 {
				return i + 1
			}
		}
	}
}

func (m *menu) shortcut() int {
	for i := range 10 {
		if m.down(0x3b + i) {
			m.release()
			return i + 1
		}
	}
	return 0
}

func (m *menu) idle() int {
	pal := m.data[0x2f9:]
	m.fade(pal, false, 240, m.selectorFrame)
	tick := func() { m.NextFrame(); m.ticker.step(m) }
	m.setScroll(468)
	tick()
	m.fade(pal, true, 240, tick)
	row, delta, pause := 468, 1, 217
	for range 1440 {
		m.setScroll(row)
		tick()
		if m.Mouse.Buttons != 0 {
			break
		}
		if m.down(1) {
			m.release()
			return -1
		}
		if n := m.shortcut(); n != 0 {
			return n
		}
		if pause > 0 {
			pause--
			continue
		}
		row += delta
		if row == 612 || row == 468 {
			delta = -delta
			pause = 216
		}
	}
	m.fade(pal, false, 240, tick)
	m.setScroll(12)
	tick()
	m.fade(pal, true, 240, tick)
	return 0
}

// Both score sheets contain four tables, each with four sets of three
// initials and eleven packed decimal digits.
func (m *menu) scores() {
	for game, name := range []string{"HISCORES.PD1", "HISCORES.PD2"} {
		off := 0x84 + game*144
		sheet := m.record(name, m.data[off:off+144])
		for i := range 16 {
			pos := 0xdc6 + 16*game + i/4*4
			x := word(m.data, pos) - 1
			y := 480 + game*160 + word(m.data, pos+2) + 11*(i%4)
			entry := sheet[9*i : 9*i+9]
			draw := func(glyph int) {
				if glyph < 0 {
					return
				}
				for dy := range 10 {
					for dx, b := range m.fonts[3200+320*dy+8*glyph:][:8] {
						if b != 0 {
							a := (y+dy)*320 + x + dx
							m.VGA.Planes[a&3][a>>2] = b
						}
					}
				}
				x += 8
			}
			for _, c := range entry[:3] {
				draw(m.glyph(c))
			}
			x += 8
			draw(int(entry[3] & 15))
			for _, pair := range entry[4:] {
				draw(int(pair >> 4))
				draw(int(pair & 15))
			}
		}
	}
}

func (m *menu) glyph(c byte) int { return bytes.IndexByte(m.data[0xc87:0xc87+39], c) }

// The ticker reads a 320-pixel window across two adjoining scanlines.
// The window advances by one pixel per tick, including the wrap tick.
type ticker struct {
	columns  [10][640]byte
	x, index int
	text     []byte
}

func (t *ticker) init(data []byte) { t.text = terminated(data[word(data, 0x3f):]) }

func (t *ticker) step(m *menu) {
	if t.x%8 == 0 && t.x < 320 && len(t.text) > 0 {
		t.index = (t.index + 1) % len(t.text)
		if g := m.glyph(t.text[t.index]); g >= 0 {
			for y := range t.columns {
				copy(t.columns[y][320+t.x:320+t.x+8], m.fonts[320*y+8*g:])
			}
		}
	}
	for y := range t.columns {
		line := &t.columns[y]
		if t.x > 0 && t.x < 320 {
			line[t.x-1] = line[320+t.x]
		}
		m.blit((y+1)*320, line[t.x:t.x+320])
	}
	t.x = (t.x + 1) % 321
}
