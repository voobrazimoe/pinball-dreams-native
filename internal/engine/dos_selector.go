package engine

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/install"
)

// DOS releases select one of four tables locally. Use the same child
// lifecycle as Deluxe, but no Deluxe executable, clips or other episode.
func loadStandalone(p Programs, data string, id int, ns int64) (*Engine, error) {
	e := &Engine{progs: p, data: data, table: (id - 1) * 4, pulses: map[uint8]int{}, resume: p.resume}
	path, prog, err := e.exe(e.table)
	if err != nil {
		return nil, err
	}
	name, program := "PDTIT.VGA", "PD.EXE"
	if id == 2 {
		name, program = "SELECT.VGA", "PD2.EXE"
	}
	var pages [2][]byte
	resource := func(name string) (string, error) { return assets.FindFile(filepath.Dir(path), name) }
	for i, n := range []string{name, "HIGHSCOR.VGA"} {
		file, err := resource(n)
		if err != nil {
			return nil, err
		}
		pages[i], err = os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		if len(pages[i]) != 320*200 {
			return nil, fmt.Errorf("invalid selector image %s", n)
		}
	}
	song, err := resource("SELECT.MOD")
	if err != nil {
		return nil, err
	}
	var intro *dosIntro
	if p.Intro {
		intro, err = loadDOSIntro(path, program)
		if err != nil {
			return nil, err
		}
	}
	menu := dos.Program{Vars: prog.Vars, DataSeg: prog.DataSeg}
	menu.Run = func(m *dos.Machine) error {
		resumed := e.resumeChild(m)
		if intro != nil && !resumed {
			e.playDOSIntro(m, intro, id)
		}
		if intro != nil || resumed {
			if err := m.Sound.PlayModule(song); err != nil {
				return err
			}
		}
		return e.selectDOS(m, path, song, id, pages, prog)
	}
	m, err := dos.LoadArgs(path, menu, "")
	if err != nil {
		return nil, err
	}
	m.Saves, m.OnSave, m.Sound = p.Saves, p.OnSave, dos.NewSound()
	initialSong := song
	if intro != nil {
		initialSong = intro.music
	}
	if err = m.Sound.PlayModule(initialSong); err != nil {
		return nil, err
	}

	e.menu = m
	e.launch(m, ns)
	return e, nil
}

func (e *Engine) selectDOS(m *dos.Machine, path, song string, id int, pages [2][]byte, prog dos.Program) error {
	v, s := m.VGA, m.Selector
	e.table = (id - 1) * 4 // the edition, for the host's table names
	v.Mode13()
	clear(v.DAC[:])
	for i, x := range s.Palette[720:768] {
		v.DAC[240+i/3][i%3] = x
	}
	if id == 1 {
		v.DAC[254] = [3]byte{47, 0, 0}
	}
	captions := append([][]byte{[]byte("F10 SETTINGS")}, bytes.Split(bytes.TrimSuffix(s.Captions, []byte{0}), []byte{0})...)
	key := func(k uint8) bool { return m.C.RB(m.DataSeg, prog.Vars["key_state"]+uint16(k>>3))&(1<<(k&7)) != 0 }
	page, line := 0, 0
	for {
		pic := bytes.Clone(pages[page])
		if page == 1 {
			drawScores(s, pic, dosScores(m, id))
		}
		v.Draw(0, pic)
		palette := s.Palette[page*768:]
		level := func(n int) {
			for i, x := range palette[:720] {
				v.DAC[i/3][i%3] = byte(int(x) * n / 16)
			}
		}
		selected := -1
		// Fade each screen over 16 pairs of retraces. Latch brief key presses
		// during the transition so the F keys always select on first press.
		settingsOpened := false
		for tick := 0; tick < 32+561; tick++ {
			if tick < 32 {
				level(tick / 2)
			}
			if tick >= 32 && (tick-32)%258 == 0 {
				drawCaption(s, pic, captions[line])
				line = (line + 1) % len(captions)
				v.Draw(189*320, pic[189*320:199*320])
			}
			m.NextFrame()
			if key(keyF10) {
				e.inOptions = true
				e.dosOptions(m, key)
				e.inOptions = false
				settingsOpened = true
				break
			}
			for i := range 4 {
				if key(keyF1 + byte(i)) {
					selected = i
				}
			}
			if key(keyEsc) {
				return nil
			}
			if selected >= 0 || key(keySpace) {
				break
			}
		}
		if settingsOpened {
			line = 0
			continue
		}
		for n := 15; n >= 0; n-- {
			level(n)
			m.NextFrame()
			m.NextFrame()
		}
		if selected < 0 {
			page ^= 1
			continue
		}
		child, err := e.loadTable(path, prog, strconv.Itoa(selected), (id-1)*4+selected)
		if err != nil {
			return err
		}
		e.table = (id-1)*4 + selected
		e.runChild(m, child)
		if err := m.Sound.PlayModule(song); err != nil {
			return err
		}
		page, line = 0, 0
	}
}

func dosScores(m *dos.Machine, id int) []byte {
	for _, dir := range []string{m.Saves, m.Dir} {
		if dir == "" {
			continue
		}
		if path, err := assets.FindFile(dir, install.Seeds[id-1]); err == nil {
			if b, err := os.ReadFile(path); err == nil && len(b) == 144 {
				return b
			}
		}
	}
	start := int(m.DataSeg)*16 + int(m.Prog.Vars["hiscore_defaults"])
	return m.C.Mem[start:][:144]
}

func drawGlyph(pic, font []byte, x, y, index int) {
	if index < 0 {
		return
	}
	for dy := range 10 {
		for dx, b := range font[dy*320+index*8:][:8] {
			if b != 0 {
				pic[(y+dy)*320+x+dx] = b
			}
		}
	}
}
func drawCaption(s *assets.Selector, pic, text []byte) {
	clear(pic[189*320 : 199*320])
	x := (320 - 8*len(text)) / 2
	for _, c := range text {
		drawGlyph(pic, s.Font[3200:], x, 189, bytes.IndexByte(s.Alphabet, c))
		x += 8
	}
}

func drawScores(s *assets.Selector, pic, records []byte) {
	for i := range 16 {
		pos := s.Positions[i/4*4:]
		x := int(binary.LittleEndian.Uint16(pos))
		y := int(binary.LittleEndian.Uint16(pos[2:])) + 11*(i%4)
		rec := records[9*i:][:9]
		for _, c := range rec[:3] {
			drawGlyph(pic, s.Font, x, y, bytes.IndexByte(s.Alphabet, c))
			x += 8
		}
		x += 8
		// The six packed BCD bytes have eleven visible digits.
		for n := 1; n < 12; n++ {
			digit := rec[3+n/2]
			if n%2 == 0 {
				digit >>= 4
			}
			drawGlyph(pic, s.Font, x, y, int(digit&15))
			x += 8
		}
	}
}
