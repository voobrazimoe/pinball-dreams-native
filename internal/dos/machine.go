// Package dos runs a program translated by tools/x86go.py: it loads the
// imported records (or an original image for comparison) and answers the
// interrupts the game uses (files, memory, vectors). It is the Go
// counterpart of tools/oracle.py and behaves the same way, so a frame here
// is a frame there.
package dos

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/options"
	"pinballdreams/internal/vga"
	"pinballdreams/internal/x86"
)

const (
	PSP     = 0x0100
	LoadSeg = assets.LoadSegment
	memTop  = 0xA000
)

// Program provides either a native entry point or CPU bindings.
type Program struct {
	Run   func(*Machine) error
	New   func(c *x86.CPU) // binds the routines to c
	Names map[string]uint16
	Vars  map[string]uint16
	// DataSeg is the program's data segment as loaded (its DataSegment).
	DataSeg uint16
	Segs    map[string]uint16
	// Setup lists the steps of the table setups (see tools/setuphints.py).
	Setup [][4]uint16
}

type stop struct{ why string }

// Machine is one run of the program.
type Machine struct {
	Selector      *assets.Selector
	effectPeriods [4]uint16
	C             *x86.CPU
	Prog          Program
	Dir           string // folder of the EXE
	Root          string // folder above it (c:\deluxe\...)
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

	// CRT is the native presenter setting exposed in a selector.
	CRT *options.CRTControl
	// Turn is the presenter's turn of the picture, likewise.
	Turn *options.TurnControl
	// Headphones is the softer stereo, likewise.
	Headphones *options.HeadphonesControl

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
	// Resume, when set, runs the game the last process left, before the menu
	// opens; false without one.
	Resume func() bool

	// Start, when set, takes the entry point's place: a restored machine
	// goes on in its main loop.
	Start func()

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

// Load reads the program data and prepares the machine to run it with the command
// tail " <table>".
func Load(exe string, prog Program, table int) (*Machine, error) {
	return LoadArgs(exe, prog, fmt.Sprintf(" %d", table))
}

// LoadArgs reads the program data and prepares the machine to run it with a command
// tail (without the CR).
func LoadArgs(exe string, prog Program, args string) (*Machine, error) {
	img, err := assets.Read(exe)
	if err != nil {
		return nil, err
	}
	c := x86.New()
	copy(c.Mem[LoadSeg*16:], img.Bytes)
	end := LoadSeg + uint16((len(img.Bytes)+15)/16) + img.Extra
	tail := args + "\r"
	psp := c.Mem[PSP*16 : PSP*16+256]
	psp[0], psp[1] = 0xCD, 0x20
	binary.LittleEndian.PutUint16(psp[2:], memTop)
	psp[0x80] = byte(len(tail) - 1)
	copy(psp[0x81:], tail)
	c.CS, c.SS, c.SP, c.DS, c.ES = LoadSeg+img.CS, LoadSeg+img.SS, img.SP, PSP, PSP
	dir := filepath.Dir(exe)
	m := &Machine{C: c, Prog: prog, Dir: dir, Root: filepath.Dir(dir), entry: img.IP,
		files: map[uint16]*file{}, nextHandle: 5, allocNext: end, cwd: dir, DataSeg: prog.DataSeg,
		drive: 3, cwds: map[uint8]string{}}
	m.Selector, m.effectPeriods = img.Selector, img.EffectPeriods
	if m.Selector != nil && prog.New != nil {
		if err := bindStandaloneTable(m, prog); err != nil {
			return nil, err
		}
	}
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
	if prog.New != nil {
		prog.New(c)
	}
	return m, nil
}

// Run runs the program until OnFrame says stop or the program exits.
func (m *Machine) Run() (why string, err error) {
	defer func() {
		for h, f := range m.files {
			f.discard()
			delete(m.files, h)
		}
	}()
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
	if m.Prog.Run != nil {
		if err := m.Prog.Run(m); err != nil {
			return "error", err
		}
		return "exit 0", nil
	}
	if m.Start != nil {
		m.Start()
	} else {
		m.C.Call(m.entry)
	}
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
				m.NextFrame()
			}
		case m.frameLoop:
			if m.DataByte("music_tick") != 0 {
				return
			}
			// the driver's timer runs the menu's callback, which moves the
			// pointer and sets music_tick; it ends in retf
			m.NextFrame()
			c.Push(c.CS)
			c.Push(m.frameLoop)
			c.Call(m.Prog.Names["menu_timer_callback"])
		case m.keyLoops[0], m.keyLoops[1]:
			m.NextFrame()
		}
		return
	}
	switch addr {
	case m.Prog.Names["wait_vsync"]:
		if m.DataByte("sound_driver_active") == 0 {
			m.NextFrame()
		}
	case m.tickLoop:
		if m.DataByte("sound_tick") != 0 {
			return
		}
		// the driver's timer would run the callback now; it ends in retf.
		// The frame is counted first, as the oracle does.
		m.NextFrame()
		c.Push(c.CS)
		c.Push(m.tickLoop)
		c.Call(m.Prog.Names["sound_timer_callback"])
	}
}

// NextFrame yields to the host for display, sound and input.
func (m *Machine) NextFrame() {
	m.Frame++
	if m.OnFrame != nil && !m.OnFrame(m) {
		panic(stop{"frames"})
	}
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
			m.Mouse.SetRange(639, 199)
		case c.AX == 0x12:
			m.VGA.SetMode12()
			m.Mouse.SetRange(639, 479)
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

// Stop ends Run from inside the program, as a frame that says stop would.
func (m *Machine) Stop() { panic(stop{"stopped"}) }
