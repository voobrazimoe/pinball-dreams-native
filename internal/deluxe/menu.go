// Package deluxe runs the Deluxe selector from the player's imported records.
// The screen layouts, palettes, fonts and text all come from DDPCMAIN.PDA.
package deluxe

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strconv"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
)

const (
	menuData  = 0x558
	keyState  = 0x1362
	lastKey   = 0x31b7
	scrollPos = 0x1350
)

// Program supplies the native menu entry point and the host input offsets.
func Program() dos.Program {
	return dos.Program{Run: run, DataSeg: menuData, Vars: map[string]uint16{
		"key_state": keyState, "last_scancode": lastKey, "scroll_pos": scrollPos,
	}}
}

type menu struct {
	cursor int // selector sprite address latched by the preceding tick
	*dos.Machine
	data, fonts []byte
	ticker      ticker
	remaining   int // active frames until the next high-score display
}

func (m *menu) segment(seg int) []byte { return m.C.Mem[seg*16 : seg*16+65536] }

func word(b []byte, i int) int { return int(binary.LittleEndian.Uint16(b[i:])) }

func terminated(b []byte) []byte {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		return b[:i]
	}
	return b
}

func file(dir, name string) []byte {
	path, err := assets.FindFile(dir, name)
	if err != nil {
		return nil
	}
	b, _ := os.ReadFile(path)
	return b
}

func (m *menu) record(name string, fallback []byte) []byte {
	for _, dir := range []string{m.Saves, m.Dir} {
		if dir != "" {
			if b := file(dir, name); len(b) == len(fallback) {
				return b
			}
		}
	}
	return bytes.Clone(fallback)
}

func (m *menu) exec(dir, name string, n int) error {
	if m.Exec == nil {
		return nil
	}
	return m.Exec(m.Machine, filepath.Join(dir, name), strconv.Itoa(n))
}

func run(machine *dos.Machine) error {
	m := &menu{Machine: machine}
	m.data = m.segment(menuData)
	m.fonts = m.segment(0x876)
	m.ticker.init(m.data)
	m.centerPointer(199)
	if m.Resume == nil || !m.Resume() {
		// Port 41h in the host timer selects track 2.
		if err := m.exec(m.Dir, "DDPCINTR.EXE", 2); err != nil {
			return err
		}
		if err := m.exec(m.Dir, "DDFLIPLY.EXE", 0); err != nil {
			return err
		}
	}
	m.fadeCurrent()
	m.remaining = 2160
	for {
		if err := m.openSelector(); err != nil {
			return err
		}
		n := m.selectItem()
		m.fade(m.data[0x2f9:], false, 256, m.selectorFrame)
		switch n {
		case -1:
			return nil
		case 9:
			m.history()
		case 10:
			if err := m.options(); err != nil {
				return err
			}
		default:
			if err := m.exec(m.Dir, "DDFLIPLY.EXE", n); err != nil {
				return err
			}
			for range 70 {
				m.NextFrame()
			}
			m.fadeCurrent()
			folder, name := "DREAMS1", "PD.EXE"
			if n > 4 {
				folder, name = "DREAMS2", "PD2.EXE"
			}
			dir, err := assets.FindFile(m.Root, folder)
			if err != nil {
				return err
			}
			if err = m.exec(dir, name, (n-1)%4); err != nil {
				return err
			}
		}
	}
}

func (m *menu) down(scan int) bool { return m.data[keyState+scan/8]&(1<<(scan%8)) != 0 }

func (m *menu) anyKey() bool {
	for _, b := range m.data[keyState : keyState+32] {
		if b != 0 {
			return true
		}
	}
	return false
}

func (m *menu) release() {
	for m.anyKey() {
		m.NextFrame()
	}
}

// Mouse coordinates in the 320-wide screens use two driver units per pixel.
func (m *menu) centerPointer(maxY int) {
	m.Mouse.SetRange(624, maxY)
	m.Mouse.Shown = -1
	m.Mouse.X, m.Mouse.Y = 320, 100
}

func (m *menu) input(scale int) (clicked, escape bool) {
	o := &m.Mouse
	clicked = o.Buttons != 0
	switch {
	case m.down(1):
		m.release()
		return false, true
	case m.down(0xc8):
		o.Move(0, -2)
	case m.down(0xd0):
		o.Move(0, 2)
	case m.down(0xcb):
		o.Move(-2*scale, 0)
	case m.down(0xcd):
		o.Move(2*scale, 0)
	case m.down(0x1c):
		m.release()
		clicked = true
	}
	return clicked, false
}

func contains(b []byte, x, y int) bool {
	return x >= word(b, 0) && x <= word(b, 4) && y >= word(b, 2) && y <= word(b, 6)
}

func hit(b []byte, x, y int) int {
	for i := range int(b[0]) {
		if contains(b[1+i*8:], x, y) {
			return i
		}
	}
	return -1
}
