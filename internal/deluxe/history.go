package deluxe

import (
	"bytes"
	"path/filepath"
	"strings"

	"pinballdreams/internal/assets"
)

// Flags and the category chooser use a 320x200 picture and a planar
// cursor. The list and the article each have their own 640x480 renderer.
func (m *menu) choose(pic, pal, buttons []byte, sprite int) int {
	if len(pic) != 64000 {
		return -1
	}
	m.modeX()
	m.NextFrame()
	clear(m.VGA.DAC[:])
	m.blit(0, pic)
	m.fade(pal, true, 256, m.NextFrame)
	picked := -1
	for {
		m.pointer(sprite, m.cursorPos(0))
		click, esc := m.input(2)
		if esc {
			break
		}
		if click {
			if i := hit(buttons, m.Mouse.X/2, m.Mouse.Y); i >= 0 {
				picked = i
				break
			}
		}
	}
	m.fade(pal, false, 256, m.NextFrame)
	return picked
}

type history struct {
	*menu
	dir                           string
	layout, font, index, articles []byte
}

func (m *menu) history() {
	dir, err := assets.FindFile(m.Root, "HISTORY")
	if err != nil {
		return
	}
	m.Mouse.X, m.Mouse.Y = 320, 100
	lang := m.choose(file(m.Dir, "DDPCLANG.VGA"), m.data[0x5f9:], m.data[0xd9d:], 0)
	if lang < 0 {
		return
	}
	layout := m.segment(0xcd2)
	read := func(off int) []byte { return file(dir, string(terminated(layout[word(layout, off+2*lang):]))) }
	h := history{menu: m, dir: dir, layout: layout, font: file(dir, "HISTORY.FNT"), index: read(0xdd2), articles: read(0xd8e)}
	if len(h.font) != 2048 || len(h.index) != 53*5 || len(h.articles) == 0 {
		return
	}
	category := m.choose(file(dir, "DDPCHIST.VGA"), layout[0xa0c:], layout[0xddc:], 2)
	for category >= 0 && category < 4 {
		row := h.list(category)
		if row < 0 {
			break
		}
		var entries [][]byte
		// Entry fields are ordered by name, factory, year, then designer.
		field := [...]int{0, 1, 3, 2}[category]
		for i := range 53 {
			entry := layout[0x14af+9*i:][:9]
			if category == 0 || int(entry[field]) == row {
				entries = append(entries, entry)
			}
		}
		if category != 0 {
			row = 0
		}
		if row >= len(entries) {
			break
		}
		category = h.browse(entries, row)
	}
	// A host stop unwinds the stack. Never yield from a deferred fade.
	m.fadeCurrent()
}

func (h *history) list(category int) int {
	// Category labels and the corresponding pointer tables in the history record.
	lists := [...]struct{ title, table, count int }{
		{0x3f7, 0x1445, 53}, {0x404, 0xebe, 10}, {0x418, 0x10c7, 29}, {0x428, 0x1174, 22},
	}
	l := lists[category]
	h.VGA.SetMode12()
	h.Mouse.SetRange(639, 479)
	h.Mouse.Shown = 0
	defer func() { h.Mouse.Shown = -1 }()
	printLine := func(y int, line []byte) {
		x := (80 - len(line)) / 2
		for i, c := range line {
			for dy, b := range h.font[int(c)*8:][:8] {
				for plane := range 4 {
					h.VGA.Planes[plane][(y+dy)*80+x+i] = b
				}
			}
		}
	}
	printLine(1, terminated(h.layout[l.title:]))
	start := (480 - 8*l.count) / 2
	for i := range l.count {
		printLine(start+i*8, terminated(h.layout[word(h.layout, l.table+i*2):]))
	}
	invert := func(row int) {
		if row < 0 || row >= l.count {
			return
		}
		a := (start + 8*row) * 80
		for i := a; i < a+8*80; i++ {
			h.VGA.Planes[0][i] = ^h.VGA.Planes[0][i]
		}
	}
	hover := -1
	for {
		h.NextFrame()
		clicked, escape := h.input(1)
		if escape {
			return -1
		}
		row := h.Mouse.Y/8 - start/8
		if hover != row {
			invert(hover)
			invert(row)
			hover = row
		}
		if clicked && row >= 0 && row < l.count {
			return row
		}
	}
}

func (h *history) browse(entries [][]byte, row int) int {
	h.VGA.SetSVGA()
	h.Mouse.SetRange(630, 464)
	picture := 0
	for {
		// The disc waits once for the new palette and once for the
		// finished page before polling again, even during a held click.
		h.NextFrame()
		if !h.article(entries[row], picture) {
			return -1
		}
		h.NextFrame()
		for {
			h.pageFrame()
			clicked, esc := h.input(1)
			if esc {
				return -1
			}
			if !clicked {
				continue
			}
			switch i := hit(h.layout[0x168c:], h.Mouse.X, h.Mouse.Y); i {
			case -1:
				continue
			case 5:
				if entries[row][4] < 2 {
					continue
				}
				picture = 1 - picture
			case 6:
				if row == 0 {
					continue
				}
				row--
				picture = 0
			case 7:
				if row+1 >= len(entries) {
					continue
				}
				row++
				picture = 0
			default:
				return i
			}
			break
		}
	}
}

func (h *history) pageFrame() {
	start := h.Mouse.Y*640 + h.Mouse.X
	var saved [160]byte
	for i, b := range h.layout[0x90c:][:160] {
		a := start + i/10*640 + i%10
		saved[i] = h.VGA.Linear[a]
		if b != 0 {
			h.VGA.Linear[a] = b
		}
	}
	h.NextFrame()
	for i, b := range saved {
		h.VGA.Linear[start+i/10*640+i%10] = b
	}
}

func (h *history) article(entry []byte, picture int) bool {
	name := string(terminated(h.layout[word(entry, 5+picture*2):]))
	pic := file(h.dir, strings.TrimSuffix(name, filepath.Ext(name))+".256")
	if len(pic) != 768+640*480 {
		return false
	}
	v := h.VGA
	for i := range 240 {
		copy(v.DAC[i][:], pic[i*3:])
	}
	for i := range 16 {
		copy(v.DAC[240+i][:], h.layout[0x16dc+i*3:])
	}
	copy(v.Linear, pic[768:])
	// The five-byte index points at a sequence of NUL-padded text lines.
	// A second picture continues an article longer than 53 lines.
	idx := h.index[int(entry[0])*5:]
	pos, count := word(idx, 0), int(idx[4])+1
	first := 0
	if picture == 1 && count > 53 {
		first = 53
	}
	for i := 0; i < min(count, first+53); i++ {
		if pos >= len(h.articles) {
			break
		}
		line := terminated(h.articles[pos:])
		pos += len(line)
		for pos < len(h.articles) && h.articles[pos] == 0 {
			pos++
		}
		if i < first {
			continue
		}
		line = bytes.TrimLeft(line, "\r\n")
		y := (i - first + 1) * 8
		for dy := range 8 {
			dst := v.Linear[(y+dy)*640+320:][:304]
			for x := range dst {
				dst[x] = 241
				if x/8 < len(line) && h.font[int(line[x/8])*8+dy]&(128>>(x%8)) != 0 {
					dst[x] = 240
				}
			}
		}
	}
	return true
}
