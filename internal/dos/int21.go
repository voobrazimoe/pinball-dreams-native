package dos

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
)

func (m *Machine) int21() {
	if os.Getenv("PD_DOSLOG") != "" {
		fmt.Fprintf(os.Stderr, "int21 AX=%04X BX=%04X CX=%04X DX=%04X\n", m.C.AX, m.C.BX, m.C.CX, m.C.DX)
	}
	c := m.C
	ah := c.AH()
	switch ah {
	case 0x62:
		c.BX = PSP
		m.DataSeg = c.DS
	case 0x48:
		if seg, ok := m.alloc(c.BX); ok {
			c.AX, c.CF = seg, false
		} else {
			c.AX, c.BX, c.CF = 8, m.largest(), true
		}
	case 0x49:
		if !m.free(c.ES) {
			c.AX, c.CF = 9, true // not a block
			return
		}
		c.CF = false
	case 0x4A:
		if ok, most := m.resize(c.ES, c.BX); !ok {
			c.AX, c.BX, c.CF = 8, most, true
			return
		}
		c.CF = false
	case 0x25:
	case 0x35:
		c.ES, c.BX = 0xF000, 0x1000+uint16(c.AL())
	case 0x0E:
		m.cwds[m.drive] = m.cwd
		m.drive = c.DL()
		if d, ok := m.cwds[m.drive]; ok {
			m.cwd = d
		}
		c.SetAL(26)
	case 0x3B:
		p := m.path(c.DS, c.DX)
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			m.cwd = p
			c.CF = false
		} else {
			c.AX, c.CF = 3, true
		}
	case 0x47: // the current folder from the drive's root, as DREAMS1
		rel, err := filepath.Rel(m.Root, m.cwd)
		if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
			rel = ""
		}
		rel = strings.ToUpper(strings.ReplaceAll(rel, "/", "\\"))
		for i := 0; i < len(rel); i++ {
			c.WB(c.DS, c.SI+uint16(i), rel[i])
		}
		c.WB(c.DS, c.SI+uint16(len(rel)), 0)
		c.CF = false
	case 0x19:
		c.SetAL(m.drive)
	case 0x3D:
		p := m.path(c.DS, c.DX)
		var f *file
		if c.AL()&3 != 0 && m.Saves != "" {
			// opened for writing: work on the copy in Saves
			if w, err := m.writable(p, false); err == nil {
				f = &file{name: w.Name(), r: w, w: w, c: w}
			}
		}
		if f == nil {
			f = m.openRead(p)
		}
		if f == nil {
			c.AX, c.CF = 2, true
			return
		}
		m.open(f)
	case 0x3C:
		p := m.path(c.DS, c.DX)
		if m.Saves == "" {
			m.open(&file{r: bytes.NewReader(nil)})
			return
		}
		w, err := m.writable(p, true)
		if err != nil {
			c.AX, c.CF = 3, true
			return
		}
		m.open(&file{name: w.Name(), r: w, w: w, c: w})
	case 0x3F:
		f := m.files[c.BX]
		if f == nil {
			c.AX, c.CF = 6, true // invalid handle
			return
		}
		buf := make([]byte, c.CX)
		n, _ := io.ReadFull(f.r, buf)
		if m.OnRead != nil && f.base != "" {
			m.OnRead(f.base, buf[:n])
		}
		a := int(c.DS)*16 + int(c.DX)
		copy(c.Mem[a:a+n], buf[:n])
		c.AX, c.CF = uint16(n), false
	case 0x40:
		f := m.files[c.BX]
		if f == nil || f.w == nil {
			c.AX, c.CF = c.CX, false
			return
		}
		a := int(c.DS)*16 + int(c.DX)
		n, err := f.w.Write(c.Mem[a : a+int(c.CX)])
		if err != nil {
			c.AX, c.CF = 0x1D, true
			return
		}
		c.AX, c.CF = uint16(n), false
	case 0x3E:
		if f := m.files[c.BX]; f != nil {
			if f.c != nil {
				f.c.Close()
			}
			delete(m.files, c.BX)
			if f.w != nil && m.OnSave != nil {
				m.OnSave(f.name)
			}
		}
		c.CF = false
	case 0x42:
		f := m.files[c.BX]
		if f == nil {
			c.AX, c.CF = 6, true
			return
		}
		pos, _ := f.r.Seek(int64(uint32(c.CX)<<16|uint32(c.DX)), int(c.AL()))
		c.AX, c.DX, c.CF = uint16(pos), uint16(pos>>16), false
	case 0x09:
	case 0x4C:
		if os.Getenv("PD_STACK") != "" {
			os.Stderr.Write(debug.Stack())
		}
		panic(stop{fmt.Sprintf("exit %d", c.AL())})
	case 0x4B:
		if m.Exec == nil || c.AL() != 0 {
			// a sound driver loaded as an overlay (AL=3): report it loaded;
			// int 66h is answered here
			c.CF = false
			return
		}
		p := m.path(c.DS, c.DX)
		// parameter block at ES:BX: environment, then the command tail
		off, seg := c.RW(c.ES, c.BX+2), c.RW(c.ES, c.BX+4)
		n := c.RB(seg, off)
		tail := make([]byte, n)
		for i := range tail {
			tail[i] = c.RB(seg, off+1+uint16(i))
		}
		if err := m.Exec(m, p, string(tail)); err != nil {
			c.AX, c.CF = 2, true
			return
		}
		c.CF = false
	default:
		panic(stop{fmt.Sprintf("int 21h ah=%02Xh", ah)})
	}
}
