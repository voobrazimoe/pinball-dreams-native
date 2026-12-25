// Package engine is the frame-by-frame contract the native hosts drive:
// actions and keys in, RGBA frames and PCM out, at the game's own tick
// rate. It runs one of the 8 tables (0-3 in PD.EXE, 4-7 in PD2.EXE) on the
// program it is given.
package engine

import (
	"errors"
	"fmt"
	"image"
	"os"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/port"
)

// Modes reported to hosts, the same numbers as the Fantasies hosts use.
const (
	ModeStartup  = 0
	ModeMenu     = 1 // table selector
	ModeOptions  = 3
	ModeAttract  = 4
	ModePlaying  = 5
	ModePaused   = 6
	ModeQuestion = 7
	ModeGameEnd  = 8
	ModeInitials = 9
	ModeQuit     = 11
	TableCount   = 8
	TickHz       = 70.086 // VGA 400-line refresh; the driver's timer follows it
	SampleRate   = 48000
)

// Programs are the two executables; a build provides them (the translated
// code now, the hand-written port later).
type Programs struct {
	PD, PD2 dos.Program
	// Menu is the Deluxe selector; when set and the game has DELUXE, the engine
	// starts in the menu, which runs the tables.
	Menu dos.Program
	// Intro enables the opening slide show before the menu clips.
	Intro bool
	// Saves is the folder for what the games write (high scores, options);
	// empty drops the writes.
	Saves string
	// OnSave hears of each file a program saved.
	OnSave func(path string)

	// suspends keeps copies of the game in progress for a suspended game,
	// resume is the one the last process left.
	suspends bool
	resume   *suspended
}

type Engine struct {
	progs Programs
	data  string // folder that holds DREAMS1 and DREAMS2
	table int

	m      *dos.Machine // the program running now: the menu or a table
	menu   *dos.Machine // the menu while it runs
	quit   bool         // stop asked: the menu stops when its table does
	run    chan bool    // true: run one frame; false: stop
	done   chan bool    // false once the program has ended
	ended  bool
	img    *image.RGBA
	scan   *image.RGBA // the visible scanlines
	full   *image.RGBA // the whole table
	start  int64
	ticks  uint64
	pulses map[uint8]int
	// clip: a clip plays (DDFLIPLY); a key or click sets skipClip
	clip, skipClip   bool
	intro, skipIntro bool
	// a nudge released sooner than keyPulseTick after it went down stays
	// down until then, for the same reason (Space confirms a letter)
	nudgeDown, nudgeUp uint64
	nudgeHeld          bool
	music              music.Mode      // M (the Core cycles it), as in Fantasies
	cd                 *cdaudio.Player // the CD's audio tracks, nil without
	mousePull          int             // the plunger pull the mouse asks for (host counts)
	mouseHeld          bool            // the mouse works the plunger
	clickFrames        int             // frames the menu's mouse button stays down
	touch              touch           // a finger on the menu's picture
	host               port.Host       // the running table's prompts and touch plunger
	pauseDue           bool            // the focus was lost in play: pause as soon as the game can
	dropPull           bool            // the touch plunger is at rest: hand it back after a frame
	last               *suspended      // the game at the start of its current state
	resume             *suspended      // the game to go on with, until its table loads
	inOptions          bool            // the DOS selector shows its settings
	fullTable          bool            // draw the whole table instead of the scrolled part
	samples            uint64          // sample frames handed to the sink
	now                int64           // the host's clock at the last Advance

	Suspended bool
	pcm       []byte // sound of the frames stepped in this Advance
}

// Load starts table (0-7) of the game in data.
func Load(progs Programs, data string, table int, ns int64) (*Engine, error) {
	e := &Engine{progs: progs, data: data, pulses: map[uint8]int{}, resume: progs.resume}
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
	dir, err := assets.FindFile(e.data, folder)
	if err != nil {
		return "", prog, err
	}
	path, err := assets.Find(dir, name)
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
	m, err := e.loadTable(path, prog, fmt.Sprintf(" %d", table%4), table)
	if err != nil {
		return err
	}
	e.table = table
	e.launch(m, ns)
	return nil
}

// launch runs m on its own goroutine, one frame per step.
func (e *Engine) launch(m *dos.Machine, ns int64) {
	e.m, e.ended, e.quit = m, false, false
	e.run, e.done = make(chan bool), make(chan bool)
	m.OnFrame = e.handshake
	go func() {
		if why, err := m.Run(); err != nil || os.Getenv("PD_DEBUG") != "" {
			fmt.Fprintf(os.Stderr, "machine stopped at frame %d: %s %v\n", m.Frame, why, err)
		}
		close(e.done)
	}()
	if _, ok := <-e.done; !ok { // first frame
		e.ended = true
	}
	e.start, e.ticks, e.samples, e.now = ns, 0, 0, ns
	e.img = image.NewRGBA(image.Rect(0, 0, 320, 400))
	e.render()
}

func (e *Engine) handshake(*dos.Machine) bool {
	e.done <- true
	return <-e.run
}

// loadTable loads table (0-7) as a machine ready to run, with the suspended
// game in it if that is the one.
func (e *Engine) loadTable(path string, prog dos.Program, args string, table int) (*dos.Machine, error) {
	e.last, e.pauseDue = nil, false
	m, err := dos.LoadArgs(path, prog, args)
	if err != nil {
		return nil, err
	}
	m.Sound = dos.NewSound()
	m.Saves, m.OnSave, m.OnRead = e.progs.Saves, e.progs.OnSave, e.readOptions
	// A private release omits the translated copies of ported routines.
	// Only oracle builds can honor the translation-only debug switch.
	oracle := m.C.Orig[prog.Names["ball_frame"]] != nil
	if prog.DataSeg != 0 && (!oracle || os.Getenv("PD_PORT") != "translated") {
		b, err := port.Install(m.C, prog)
		if err != nil {
			return nil, err
		}
		// a new ball comes at once, as in Fantasies (mess, 2026-12-10)
		b.QuickServe = true
		e.host = port.Host{}
		b.Host = &e.host
		if e.progs.suspends {
			e.watch(m, b, table)
		}
		if s := e.resume; s != nil {
			e.resume = nil
			if s.Table != table {
				err = errors.New("it is of another table")
			} else {
				err = e.resumeTable(m, b, s)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "the suspended game is not restored:", err)
				return e.loadTable(path, prog, args, table)
			}
		}
	}
	return m, nil
}

func (e *Engine) stop() {
	if e.m == nil || e.ended {
		return
	}
	e.quit = true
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
	if e.nudgeHeld && !e.ended && e.nudgeUp != 0 && e.ticks >= e.nudgeUp {
		e.m.SetBinding("key_nudge", false)
		e.nudgeHeld, e.nudgeUp = false, 0
	}
	e.mousePlunger()
	e.pressPause()
	if e.clickFrames > 0 {
		if e.clickFrames--; e.clickFrames == 0 {
			e.m.Mouse.Buttons &^= 1
			if e.touch.tapped {
				e.touch.lift(&e.m.Mouse)
			}
		}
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
	if e.dropPull {
		e.host.Pulling, e.dropPull = false, false
	}
	e.ticks++
	e.applyMusic()
	total := uint64(float64(e.ticks) * SampleRate / TickHz)
	pcm := e.m.Sound.Render(int(total - e.samples))
	if e.m.CD != nil && e.m.CD.Playing() {
		mix(pcm, e.m.CD.Render(int(total-e.samples)))
	}
	e.pcm = append(e.pcm, pcm...)
	e.samples = total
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

// State reports the tick, a host mode and the table.
func (e *Engine) State() (tick uint64, mode uint32, table uint32, quit bool) {
	if e.ended {
		return e.ticks, ModeQuit, uint32(e.table), true
	}
	if e.intro || e.clip {
		return e.ticks, ModeStartup, uint32(e.table), false
	}
	if e.inOptions {
		return e.ticks, ModeOptions, uint32(e.table), false
	}
	if e.m == e.menu {
		return e.ticks, ModeMenu, uint32(e.table), false
	}
	if e.host.Question {
		return e.ticks, ModeQuestion, uint32(e.table), false
	}
	if e.host.Initials {
		return e.ticks, ModeInitials, uint32(e.table), false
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

// Playing reports whether a table is in play: not the menu, the attract
// mode or the high score entry, where S is a letter.
func (e *Engine) Playing() bool {
	if e.ended || e.m == e.menu {
		return false
	}
	if _, ok := e.m.Prog.Vars["game_state"]; !ok {
		return false // the intro
	}
	st := e.m.DataByte("game_state") & 0x0F
	return st != 2 && st != 7
}
