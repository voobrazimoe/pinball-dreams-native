// Package dos runs a program translated by tools/x86go.py: it loads the
// player's EXE image into the x86 machine like DOS does and answers the
// interrupts the game uses (files, memory, vectors). It is the Go
// counterpart of tools/oracle.py and behaves the same way, so a frame here
// is a frame there.
package dos

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"

	"pinballdreams/internal/vga"
	"pinballdreams/internal/x86"
)

const (
	PSP     = 0x0100
	LoadSeg = PSP + 0x10
	memTop  = 0xA000
)

// Program is what a generated package provides.
type Program struct {
	New   func(c *x86.CPU) // binds the routines to c
	Names map[string]uint16
	Vars  map[string]uint16
	// DataSeg is the program's data segment as loaded (its DataSegment).
	DataSeg uint16
	Segs    map[string]uint16
	// Setup lists the steps of the table setups (see tools/setuphints.py).
	Setup [][4]uint16
}

type file struct {
	name string // the saved file's path, when written
	base string // the file's name, upper case
	r    io.ReadSeeker
	w    io.Writer // nil: writes are dropped
	c    io.Closer
	keep bool
}

type stop struct{ why string }

// Machine is one run of the program.
type Machine struct {
	C    *x86.CPU
	Prog Program
	Dir  string // folder of the EXE
	Root string // folder above it (c:\deluxe\...)
	// OnSave, when set, hears of each file the program wrote and closed.
	OnSave func(path string)
	// OnRead sees (and may change) what the program reads from a file,
	// by the file's upper case name
	OnRead func(name string, data []byte)
	// Saves takes the files the program writes (high scores, options),
	// flat by name; they shadow Root's files. Empty drops writes, so the
	// player's game folder is never changed.
	Saves   string
	DataSeg uint16
	Frame   int
	VGA     *vga.VGA

	// OnFrame runs after every game frame; returning false stops Run.
	OnFrame func(m *Machine) bool
	// Sound, when set, plays what the game asks of its sound driver.
	Sound *Sound
	// CD plays the CD audio tracks MSCDEX is asked for (the intro); nil
	// without them
	CD *cdaudio.Player
	// Mouse answers int 33h.
	Mouse Mouse
	// Exec, when set, runs a program the menu starts (int 21h 4Bh) and
	// returns when it ends; without it every exec reports success at once.
	// path is the resolved file, tail the command tail without the CR.
	Exec func(m *Machine, path, tail string) error

	entry      uint16
	files      map[uint16]*file
	nextHandle uint16
	allocNext  uint16     // the first paragraph after the program
	blocks     []memBlock // int 21h 48h blocks, by segment
	tickLoop   uint16
	frameLoop  uint16
	keyLoops   [2]uint16 // the menu's busy waits on keys
	cwd        string    // current folder, changed by int 21h 3Bh
	// DOS keeps a current folder per drive. The game runs from D: (the CD
	// in the GOG setup); PD.EXE changes C: to \DELUXE to load the sound
	// driver and goes back to D:, whose folder stays DREAMS1.
	drive uint8
	cwds  map[uint8]string
}

// Load reads the EXE and prepares the machine to run it with the command
// tail " <table>".
func Load(exe string, prog Program, table int) (*Machine, error) {
	return LoadArgs(exe, prog, fmt.Sprintf(" %d", table))
}

// LoadArgs reads the EXE and prepares the machine to run it with a command
// tail (without the CR).
func LoadArgs(exe string, prog Program, args string) (*Machine, error) {
	d, err := os.ReadFile(exe)
	if err != nil {
		return nil, err
	}
	if len(d) < 0x1C || d[0] != 'M' || d[1] != 'Z' {
		return nil, errors.New("not an MZ executable")
	}
	h := func(i int) uint16 { return binary.LittleEndian.Uint16(d[2+2*i:]) }
	lastp, pages, nrel, hdr, minx := h(0), h(1), h(2), h(3), h(4)
	ss, sp, ip, cs, relo := h(6), h(7), h(9), h(10), h(11)
	size := int(pages) * 512
	if lastp != 0 {
		size -= 512 - int(lastp)
	}
	img := d[int(hdr)*16 : size]
	c := x86.New()
	copy(c.Mem[LoadSeg*16:], img)
	for i := 0; i < int(nrel); i++ {
		o := binary.LittleEndian.Uint16(d[int(relo)+4*i:])
		s := binary.LittleEndian.Uint16(d[int(relo)+4*i+2:])
		a := int(LoadSeg+s)*16 + int(o)
		v := binary.LittleEndian.Uint16(c.Mem[a:]) + LoadSeg
		binary.LittleEndian.PutUint16(c.Mem[a:], v)
	}
	end := LoadSeg + uint16((len(img)+15)/16) + minx
	tail := args + "\r"
	psp := c.Mem[PSP*16 : PSP*16+256]
	psp[0], psp[1] = 0xCD, 0x20
	binary.LittleEndian.PutUint16(psp[2:], memTop)
	psp[0x80] = byte(len(tail) - 1)
	copy(psp[0x81:], tail)
	c.CS, c.SS, c.SP, c.DS, c.ES = LoadSeg+cs, LoadSeg+ss, sp, PSP, PSP
	dir := filepath.Dir(exe)
	m := &Machine{C: c, Prog: prog, Dir: dir, Root: filepath.Dir(dir), entry: ip,
		files: map[uint16]*file{}, nextHandle: 5, allocNext: end, cwd: dir, DataSeg: prog.DataSeg,
		drive: 3, cwds: map[uint8]string{}}
	m.VGA = vga.New()
	c.Video = m.VGA
	c.Int = m.interrupt
	c.In = m.in
	c.Out = m.out
	c.Hook = m.hook
	if a, ok := prog.Names["wait_vsync"]; ok {
		m.tickLoop = a + 0x13
	}
	if a, ok := prog.Names["wait_frame"]; ok {
		m.frameLoop = a + 0x14 // the loop on the music tick flag
	}
	// The menu waits for keys in loops that see no frame; the host needs
	// one to deliver the keys.
	for i, n := range []string{"wait_keys_released", "wait_key_down"} {
		if a, ok := prog.Names[n]; ok {
			m.keyLoops[i] = a + 0x0B
		}
	}
	prog.New(c)
	return m, nil
}

// Run runs the program until OnFrame says stop or the program exits.
func (m *Machine) Run() (why string, err error) {
	defer func() {
		if r := recover(); r != nil {
			if s, ok := r.(stop); ok {
				why = s.why
				return
			}
			if os.Getenv("PD_STACK") != "" {
				os.Stderr.Write(debug.Stack())
			}
			err = fmt.Errorf("%v (frame %d)", r, m.Frame)
		}
	}()
	m.C.Call(m.entry)
	return "returned", nil
}

func (m *Machine) DataByte(v string) uint8 { return m.C.RB(m.DataSeg, m.Prog.Vars[v]) }

func (m *Machine) hook(addr uint16) {
	c := m.C
	if m.frameLoop != 0 {
		// the menu: a frame is the vertical retrace or, while music plays,
		// the driver's tick, which sets music_tick
		switch addr {
		case m.Prog.Names["wait_frame"]:
			if m.DataByte("music_on") == 0 {
				m.frame()
			}
		case m.frameLoop:
			if m.DataByte("music_tick") != 0 {
				return
			}
			// the driver's timer runs the menu's callback, which moves the
			// pointer and sets music_tick; it ends in retf
			m.frame()
			c.Push(c.CS)
			c.Push(m.frameLoop)
			c.Call(m.Prog.Names["menu_timer_callback"])
		case m.keyLoops[0], m.keyLoops[1]:
			m.frame()
		}
		return
	}
	if a, ok := m.Prog.Names["wait_retrace"]; ok && addr == a+0x22 {
		// the intro (DDPCINTR) waits for the vertical retrace
		m.frame()
		return
	}
	switch addr {
	case m.Prog.Names["wait_vsync"]:
		if m.DataByte("sound_driver_active") == 0 {
			m.frame()
		}
	case m.tickLoop:
		if m.DataByte("sound_tick") != 0 {
			return
		}
		// the driver's timer would run the callback now; it ends in retf.
		// The frame is counted first, as the oracle does.
		m.frame()
		c.Push(c.CS)
		c.Push(m.tickLoop)
		c.Call(m.Prog.Names["sound_timer_callback"])
	}
}

func (m *Machine) frame() {
	m.Frame++
	if m.OnFrame != nil && !m.OnFrame(m) {
		panic(stop{"frames"})
	}
}

// SetKey sets or clears a scancode in the game's key_state bitmap.
func (m *Machine) SetKey(code uint8, down bool) {
	a := m.Prog.Vars["key_state"] + uint16(code>>3)
	b := m.C.RB(m.DataSeg, a)
	bit := uint8(1) << (code & 7)
	if down {
		b |= bit
	} else {
		b &^= bit
	}
	m.C.WB(m.DataSeg, a, b)
	if v, ok := m.Prog.Vars["last_scancode"]; ok {
		// the menu's keyboard handler keeps the last code (80h set for
		// E0-prefixed keys), make or break
		m.C.WB(m.DataSeg, v, code)
	}
}

// SetBinding holds or releases the key named by a binding variable: a word
// with the key_state byte index in the low byte and the bit mask in the high.
func (m *Machine) SetBinding(v string, down bool) {
	if _, ok := m.Prog.Vars[v]; !ok {
		return
	}
	w := m.C.RW(m.DataSeg, m.Prog.Vars[v])
	a := m.Prog.Vars["key_state"] + w&0xFF
	b := m.C.RB(m.DataSeg, a)
	if down {
		b |= uint8(w >> 8)
	} else {
		b &^= uint8(w >> 8)
	}
	m.C.WB(m.DataSeg, a, b)
}

// BindingCode is the make code of the key a binding variable names.
func (m *Machine) BindingCode(v string) uint8 {
	w := m.C.RW(m.DataSeg, m.Prog.Vars[v])
	code := uint8(w) << 3
	for mask := uint8(w >> 8); mask > 1; mask >>= 1 {
		code++
	}
	return code
}

func (m *Machine) in(port uint16) uint8 {
	if port >= 0x3C0 && port <= 0x3DF {
		return m.VGA.In(port)
	}
	return 0
}

func (m *Machine) out(port uint16, v uint8) {
	if port >= 0x3C0 && port <= 0x3DF {
		m.VGA.Out(port, v)
	}
}

func (m *Machine) interrupt(n byte) {
	c := m.C
	switch n {
	case 0x21:
		m.int21()
	case 0x10:
		switch {
		case c.AX == 0x13:
			m.VGA.Mode13()
			m.Mouse.modeRange(639, 199)
		case c.AX == 0x12:
			m.VGA.SetMode12()
			m.Mouse.modeRange(639, 479)
		case c.AH() == 0x4F:
			m.vesa()
		}
	case 0x33:
		m.mouse()
	case 0x2F:
		m.mscdex()
	case 0x66:
		if m.Sound != nil {
			m.Sound.int66(m)
		} else {
			c.AX = 0
		}
	case 0x20:
		panic(stop{"int 20h"})
	default:
		panic(stop{fmt.Sprintf("int %02Xh", n)})
	}
}

func (m *Machine) path(seg, off uint16) string {
	a := int(seg)*16 + int(off)
	b := m.C.Mem[a : a+128]
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	name := strings.ReplaceAll(string(b), "\\", "/")
	if i := strings.IndexByte(name, ':'); i >= 0 {
		name = name[i+1:]
	}
	var parts []string
	for _, p := range strings.Split(name, "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	cur := m.cwd
	if strings.HasPrefix(name, "/") || len(parts) > 0 && strings.EqualFold(parts[0], "deluxe") {
		// the drive's root is the folder above the program's
		cur = m.Root
	}
	for _, p := range parts {
		if p == "." {
			continue
		}
		if p == ".." {
			cur = filepath.Dir(cur)
			continue
		}
		next := filepath.Join(cur, p)
		if ents, err := os.ReadDir(cur); err == nil {
			for _, e := range ents {
				if strings.EqualFold(e.Name(), p) {
					next = filepath.Join(cur, e.Name())
					break
				}
			}
		}
		cur = next
	}
	return cur
}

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

// mouse answers int 33h: no mouse for now, so the menu is driven by keys.
// Mouse is the int 33h mouse: when Present, the program sees a two-button
// mouse at X, Y (clamped to the range it sets) with Buttons down.
type Mouse struct {
	Present bool
	X, Y    int
	Buttons uint16
	// Shown is the driver's cursor counter: the driver draws its own
	// pointer while it is 0 (int 33h AX=1 raises it, AX=2 lowers it)
	Shown      int
	minX, maxX int
	minY, maxY int
}

// modeRange is what a mouse driver does when the video mode changes: the
// pointer's range becomes the new screen's.
func (o *Mouse) modeRange(maxX, maxY int) {
	o.minX, o.maxX, o.minY, o.maxY = 0, maxX, 0, maxY
	o.Move(0, 0)
}

// Move moves the pointer by dx, dy within the program's range.
func (o *Mouse) Move(dx, dy int) {
	o.X = max(o.minX, min(o.maxX, o.X+dx))
	o.Y = max(o.minY, min(o.maxY, o.Y+dy))
}

func (m *Machine) mouse() {
	c, o := m.C, &m.Mouse
	switch c.AX {
	case 0:
		if !o.Present {
			c.AX, c.BX = 0, 0
			return
		}
		// the range is the screen's, as a driver sets it for the mode
		maxY := 199
		if m.VGA.Mode12 || m.VGA.SVGA {
			maxY = 479
		}
		*o = Mouse{Present: true, Buttons: o.Buttons, Shown: -1, maxX: 639, maxY: maxY}
		o.X, o.Y = 320, (maxY+1)/2
		c.AX, c.BX = 0xFFFF, 2
	case 1:
		o.Shown = min(o.Shown+1, 0)
	case 2:
		o.Shown--
	case 3:
		c.BX, c.CX, c.DX = o.Buttons, uint16(o.X), uint16(o.Y)
	case 4:
		o.X, o.Y = int(int16(c.CX)), int(int16(c.DX))
		o.Move(0, 0)
	case 7:
		o.minX, o.maxX = int(int16(c.CX)), int(int16(c.DX))
		o.Move(0, 0)
	case 8:
		o.minY, o.maxY = int(int16(c.CX)), int(int16(c.DX))
		o.Move(0, 0)
	}
}

// vesa answers the VBE calls the menu's history pages make: a VBE 1.2
// card whose only mode is 101h (640x480, 256 colours, one 64 KB window).
func (m *Machine) vesa() {
	c := m.C
	fill := func(off uint16, n int) {
		for i := 0; i < n; i++ {
			c.WB(c.ES, c.DI+off+uint16(i), 0)
		}
	}
	switch c.AL() {
	case 0x00: // controller info at ES:DI, the mode list inside it
		fill(0, 256)
		for i, b := range []byte("VESA") {
			c.WB(c.ES, c.DI+uint16(i), b)
		}
		c.WW(c.ES, c.DI+4, 0x0102)
		c.WW(c.ES, c.DI+0x0E, c.DI+0x22)
		c.WW(c.ES, c.DI+0x10, c.ES)
		c.WW(c.ES, c.DI+0x12, 5) // 64 KB blocks of memory
		c.WW(c.ES, c.DI+0x22, 0x101)
		c.WW(c.ES, c.DI+0x24, 0xFFFF)
	case 0x01: // mode info at ES:DI
		if c.CX&0x1FF != 0x101 {
			c.AX = 0x014F
			return
		}
		fill(0, 256)
		c.WW(c.ES, c.DI, 0x1B) // supported, colour, graphics
		c.WB(c.ES, c.DI+2, 7)  // window A: there, readable, writable
		c.WW(c.ES, c.DI+4, 64) // granularity, KB
		c.WW(c.ES, c.DI+6, 64) // window size, KB
		c.WW(c.ES, c.DI+8, 0xA000)
		c.WW(c.ES, c.DI+0x10, vga.SVGAWidth)
		c.WW(c.ES, c.DI+0x12, vga.SVGAWidth)
		c.WW(c.ES, c.DI+0x14, vga.SVGAHeight)
		c.WB(c.ES, c.DI+0x16, 8)
		c.WB(c.ES, c.DI+0x17, 16)
		c.WB(c.ES, c.DI+0x18, 1)
		c.WB(c.ES, c.DI+0x19, 8)
		c.WB(c.ES, c.DI+0x1A, 1)
		c.WB(c.ES, c.DI+0x1B, 4) // packed pixels
	case 0x02:
		if c.BX&0x1FF != 0x101 {
			c.AX = 0x014F
			return
		}
		m.VGA.SetSVGA()
	case 0x05:
		if c.BH() == 0 {
			m.VGA.Bank = int(c.DX)
		} else {
			c.DX = uint16(m.VGA.Bank)
		}
	default:
		c.AX = 0x014F
		return
	}
	c.AX = 0x004F
}

// openRead opens p for reading: the copy in Saves first, then Root.
func (m *Machine) openRead(p string) *file {
	for _, n := range []string{m.saved(p), p} {
		if r, err := os.Open(n); err == nil {
			return &file{r: r, c: r, base: strings.ToUpper(filepath.Base(p))}
		}
	}
	if strings.EqualFold(filepath.Base(p), "SOUND.CFG") {
		// written by SETSOUND.EXE; stand in for "no sound card"
		return &file{r: bytes.NewReader([]byte("NOSOUND.SDR\x00\x00\x00"))}
	}
	return nil
}

// saved is where p (a file under Root) goes in Saves: flat, by its upper
// case name, as Fantasies keeps PINBALL.CFG and TABLEn.HI (the games write
// HISCORES.PD1, HISCORES.PD2 and DDPCOPTN.BIN). Outside Root or without
// Saves it is p.
func (m *Machine) saved(p string) string {
	rel, err := filepath.Rel(m.Root, p)
	if m.Saves == "" || err != nil || strings.HasPrefix(rel, "..") {
		return p
	}
	return filepath.Join(m.Saves, strings.ToUpper(filepath.Base(p)))
}

// writable opens p's copy in Saves for reading and writing: emptied when
// create, else copied from Root the first time.
func (m *Machine) writable(p string, create bool) (*os.File, error) {
	s := m.saved(p)
	if s == p {
		return nil, os.ErrPermission
	}
	if err := os.MkdirAll(filepath.Dir(s), 0o700); err != nil {
		return nil, err
	}
	if create {
		return os.Create(s)
	}
	if _, err := os.Stat(s); err != nil {
		b, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(s, b, 0o600); err != nil {
			return nil, err
		}
	}
	return os.OpenFile(s, os.O_RDWR, 0)
}

func (m *Machine) open(f *file) {
	h := m.nextHandle
	m.nextHandle++
	m.files[h] = f
	m.C.AX, m.C.CF = h, false
}

// Stop ends Run from inside the program, as a frame that says stop would.
func (m *Machine) Stop() { panic(stop{"stopped"}) }

// Cwd is the program's current folder.
func (m *Machine) Cwd() string { return m.cwd }

// memBlock is a block of conventional memory a program allocated.
type memBlock struct{ seg, size uint16 }

// alloc finds the first gap of n paragraphs between the program and the
// top of memory, as DOS's first fit does.
func (m *Machine) alloc(n uint16) (uint16, bool) {
	at := uint32(m.allocNext)
	for i, b := range m.blocks {
		if at+uint32(n) <= uint32(b.seg) {
			m.blocks = append(m.blocks[:i], append([]memBlock{{uint16(at), n}}, m.blocks[i:]...)...)
			return uint16(at), true
		}
		at = uint32(b.seg) + uint32(b.size)
	}
	if at+uint32(n) > memTop {
		return 0, false
	}
	m.blocks = append(m.blocks, memBlock{uint16(at), n})
	return uint16(at), true
}

// largest is the biggest free gap, in paragraphs.
func (m *Machine) largest() uint16 {
	at, most := uint32(m.allocNext), uint32(0)
	for _, b := range m.blocks {
		most = max(most, uint32(b.seg)-at)
		at = uint32(b.seg) + uint32(b.size)
	}
	return uint16(max(most, memTop-at))
}

func (m *Machine) free(seg uint16) bool {
	for i, b := range m.blocks {
		if b.seg == seg {
			m.blocks = append(m.blocks[:i], m.blocks[i+1:]...)
			return true
		}
	}
	// the program's own memory (its PSP block) and others DOS would know
	return seg < m.allocNext
}

// resize grows or shrinks an allocated block in place; the program's own
// block (below allocNext) always succeeds, as its size is not tracked.
func (m *Machine) resize(seg, n uint16) (bool, uint16) {
	for i, b := range m.blocks {
		if b.seg != seg {
			continue
		}
		end := uint32(memTop)
		if i+1 < len(m.blocks) {
			end = uint32(m.blocks[i+1].seg)
		}
		if uint32(seg)+uint32(n) > end {
			return false, uint16(end - uint32(seg))
		}
		m.blocks[i].size = n
		return true, n
	}
	return true, n
}
