// Package engine is the frame-by-frame contract the native hosts drive:
// actions and keys in, RGBA frames and PCM out, at the game's own tick
// rate. It runs one of the 8 tables (0-3 in PD.EXE, 4-7 in PD2.EXE) on the
// program it is given.
package engine

import (
	"errors"
	"image"
	"os"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/gamedata"
	"pinballdreams/internal/port"
)

type Action uint32

const (
	Left Action = iota
	Right
	Spring
	Tilt
)

// Modes reported to hosts, the same numbers as the Fantasies hosts use.
const (
	ModeStartup  = 0
	ModeAttract  = 4
	ModePlaying  = 5
	ModePaused   = 6
	ModeGameEnd  = 8
	ModeQuit     = 11
	TableCount   = 8
	TickHz       = 70.086 // VGA 400-line refresh; the driver's timer follows it
	SampleRate   = 48000
	keyPulseTick = 3 // frames a key press from Key stays down
)

// Programs are the two executables; a build provides them (the translated
// code now, the hand-written port later).
type Programs struct {
	PD, PD2 dos.Program
}

type Engine struct {
	progs Programs
	data  string // folder that holds DREAMS1 and DREAMS2
	table int

	m       *dos.Machine
	run     chan bool // true: run one frame; false: stop
	done    chan bool // false once the program has ended
	ended   bool
	img     *image.RGBA
	start   int64
	ticks   uint64
	pulses  map[uint8]int
	samples uint64 // sample frames handed to the sink
	now     int64  // the host's clock at the last Advance

	Suspended bool
	pcm       []byte // sound of the frames stepped in this Advance
}

// Load starts table (0-7) of the game in data.
func Load(progs Programs, data string, table int, ns int64) (*Engine, error) {
	e := &Engine{progs: progs, data: data, pulses: map[uint8]int{}}
	if err := e.SetTable(table, ns); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Engine) exe(table int) (string, dos.Program, error) {
	folder, name, prog := "DREAMS1", "PD.EXE", e.progs.PD
	if table >= 4 {
		folder, name, prog = "DREAMS2", "PD2.EXE", e.progs.PD2
	}
	dir, err := gamedata.FindFile(e.data, folder)
	if err != nil {
		return "", prog, err
	}
	path, err := gamedata.FindFile(dir, name)
	return path, prog, err
}

// SetTable restarts the game on another table.
func (e *Engine) SetTable(table int, ns int64) error {
	if table < 0 || table >= TableCount {
		return errors.New("table out of range")
	}
	e.stop()
	path, prog, err := e.exe(table)
	if err != nil {
		return err
	}
	m, err := dos.Load(path, prog, table%4)
	if err != nil {
		return err
	}
	m.Sound = dos.NewSound()
	// the hand-written routines; PD_PORT=translated keeps the translation
	if prog.DataSeg != 0 && os.Getenv("PD_PORT") != "translated" {
		if _, err := port.Install(m.C, prog); err != nil {
			return err
		}
	}
	e.table, e.m, e.ended = table, m, false
	e.run, e.done = make(chan bool), make(chan bool)
	m.OnFrame = func(*dos.Machine) bool {
		e.done <- true
		return <-e.run
	}
	go func() {
		m.Run()
		close(e.done)
	}()
	if _, ok := <-e.done; !ok { // first frame
		e.ended = true
	}
	e.start, e.ticks, e.samples, e.now = ns, 0, 0, ns
	e.img = image.NewRGBA(image.Rect(0, 0, 320, 400))
	e.render()
	return nil
}

func (e *Engine) stop() {
	if e.m == nil || e.ended {
		return
	}
	e.run <- false
	for range e.done {
	}
	e.ended = true
}

func (e *Engine) Destroy() { e.stop() }

func (e *Engine) Table() int { return e.table }

// step runs one game frame.
func (e *Engine) step() {
	if e.ended {
		return
	}
	for code, n := range e.pulses {
		if n--; n <= 0 {
			e.m.SetKey(code, false)
			delete(e.pulses, code)
		} else {
			e.pulses[code] = n
		}
	}
	e.run <- true
	if _, ok := <-e.done; !ok {
		e.ended = true
	}
	e.ticks++
	total := uint64(float64(e.ticks) * SampleRate / TickHz)
	e.pcm = append(e.pcm, e.m.Sound.Render(int(total-e.samples))...)
	e.samples = total
}

func (e *Engine) render() {
	if n := e.m.VGA.Scanlines(); n != e.img.Rect.Dy() && n > 0 && n <= 600 {
		e.img = image.NewRGBA(image.Rect(0, 0, 320, n))
	}
	e.m.VGA.Render(e.img)
}

// Advance runs the frames due at ns and hands their sound to sink.
func (e *Engine) Advance(ns int64, sink func([]byte)) {
	e.now = ns
	if e.Suspended {
		e.start = ns - int64(float64(e.ticks)*1e9/TickHz)
		return
	}
	due := uint64(float64(ns-e.start) * TickHz / 1e9)
	if due > e.ticks+8 { // after a stall, don't race to catch up
		e.start = ns - int64(float64(e.ticks+8)*1e9/TickHz)
		due = e.ticks + 8
	}
	stepped := 0
	e.pcm = e.pcm[:0]
	for e.ticks < due && !e.ended {
		e.step()
		stepped++
	}
	if stepped > 0 {
		e.render()
		if sink != nil && len(e.pcm) > 0 {
			sink(e.pcm)
		}
	}
}

// next is the host clock at which the next frame is due.
func (e *Engine) next() int64 {
	return e.start + int64(float64(e.ticks+1)*1e9/TickHz)
}

// Frame is the last rendered frame; it is reused by the next Advance.
func (e *Engine) Frame() *image.RGBA { return e.img }

// SetAction holds or releases a logical control. The game tests the keys
// its options name (DDPCOPTN.BIN, defaults Shift, Shift, Space, Down; the
// shipped file sets both Ctrl keys for the flippers), so the action sets the
// key_state bit of the binding the game has loaded, whatever key that is.
func (e *Engine) SetAction(a Action, down bool) error {
	var binding string
	switch a {
	case Left:
		binding = "key_left_flipper"
	case Right:
		binding = "key_right_flipper"
	case Spring:
		binding = "key_plunger"
	case Tilt:
		binding = "key_nudge"
	default:
		return errors.New("unknown action")
	}
	if !e.ended {
		e.m.SetBinding(binding, down)
	}
	return nil
}

// Key presses a DOS make code for a few frames (F1-F4, Esc, letters).
// Tab switches to the next table, on the host's clock of the last Advance.
func (e *Engine) Key(code uint8) {
	if code == 0x0F {
		e.SetTable((e.table+1)%TableCount, e.now)
		return
	}
	if e.ended {
		return
	}
	e.m.SetKey(code, true)
	e.pulses[code] = keyPulseTick
}

// State reports the tick, a host mode and the table.
func (e *Engine) State() (tick uint64, mode uint32, table uint32, quit bool) {
	if e.ended {
		return e.ticks, ModeQuit, uint32(e.table), true
	}
	switch e.m.DataByte("game_state") & 0x0F {
	case 0, 0x0A:
		mode = ModeQuit
	case 1:
		mode = ModeStartup
	case 2:
		mode = ModeAttract
	case 7:
		mode = ModeGameEnd
	case 8:
		mode = ModePaused
	default:
		mode = ModePlaying
	}
	return e.ticks, mode, uint32(e.table), false
}
