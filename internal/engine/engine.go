// Package engine is the frame-by-frame contract the native hosts drive:
// actions and keys in, RGBA frames and PCM out, at the game's own tick
// rate. It runs one of the 8 tables (0-3 in PD.EXE, 4-7 in PD2.EXE) on the
// program it is given.
package engine

import (
	"errors"
	"fmt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
	"image"
	"os"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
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
	ModeStartup = 0
	ModeAttract = 4
	ModePlaying = 5
	ModePaused  = 6
	ModeGameEnd = 8
	ModeQuit    = 11
	ModeMenu    = 12 // table selector
	TableCount  = 8
	TickHz      = 70.086 // VGA 400-line refresh; the driver's timer follows it
	SampleRate  = 48000
	// keyPulseTick is how many frames a key press from Key stays down. The
	// high score entry reads the keys every 6 frames, so a shorter press
	// can be missed.
	keyPulseTick = 8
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
	samples            uint64          // sample frames handed to the sink
	now                int64           // the host's clock at the last Advance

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
	m, err := e.loadTable(path, prog, fmt.Sprintf(" %d", table%4))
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

// table loads table (0-7) as a machine ready to run.
func (e *Engine) loadTable(path string, prog dos.Program, args string) (*dos.Machine, error) {
	m, err := dos.LoadArgs(path, prog, args)
	if err != nil {
		return nil, err
	}
	m.Sound = dos.NewSound()
	m.Saves, m.OnSave, m.OnRead = e.progs.Saves, e.progs.OnSave, e.readOptions
	if m.Selector != nil {
		m.OnRead = func(name string, b []byte) {
			e.readOptions(name, b)
			// These editions have no 350-line CRTC tables.
			if name == "DDPCOPTN.BIN" && len(b) == 13 {
				b[12] = 1
			}
		}
	}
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
	if e.clickFrames > 0 {
		if e.clickFrames--; e.clickFrames == 0 {
			e.m.Mouse.Buttons &^= 1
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

// render draws the frame with one row per line of video memory: the
// tables' 200 lines doubled to 400 scanlines come out as 320x200, the
// menu's 400 real lines as 320x400, the high resolution option as 320x350,
// the history pages (VESA mode 101h) as 640x480.
func (e *Engine) render() {
	v := e.m.VGA
	n := v.Scanlines()
	if n <= 0 || n > 600 {
		return
	}
	w := v.Width()
	if e.scan == nil || e.scan.Rect.Dy() != n || e.scan.Rect.Dx() != w {
		e.scan = image.NewRGBA(image.Rect(0, 0, w, n))
	}
	v.Render(e.scan)
	if m := &e.m.Mouse; m.Present && m.Shown >= 0 && w == 640 {
		drawPointer(e.scan, m.X, m.Y)
	}
	r := max(v.Repeat(), 1)
	if r == 1 {
		e.img = e.scan
		return
	}
	if e.img == nil || e.img == e.scan || e.img.Rect.Dy() != n/r || e.img.Rect.Dx() != w {
		e.img = image.NewRGBA(image.Rect(0, 0, w, n/r))
	}
	for y := 0; y < n/r; y++ {
		copy(e.img.Pix[y*e.img.Stride:(y+1)*e.img.Stride], e.scan.Pix[y*r*e.scan.Stride:])
	}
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
	if e.intro {
		return nil
	}
	var binding string
	if e.InMenu() {
		// the menu moves its pointer with the cursor keys: the left
		// flipper up, the right flipper and the spring down; at the top
		// or bottom edge the menu scrolls
		switch a {
		case Left:
			e.m.SetKey(0xC8, down)
		case Right, Spring:
			e.m.SetKey(0xD0, down)
		case Tilt:
			// Space: a key for the options' key definition
			e.m.SetKey(0x39, down)
		}
		return nil
	}
	switch a {
	case Left:
		binding = "key_left_flipper"
	case Right:
		binding = "key_right_flipper"
	case Spring:
		binding = "key_plunger"
	case Tilt:
		binding = "key_nudge"
		if e.ended {
			return nil
		}
		if down {
			e.nudgeDown, e.nudgeUp, e.nudgeHeld = e.ticks, 0, true
		} else if e.nudgeHeld && e.ticks < e.nudgeDown+keyPulseTick {
			e.nudgeUp = e.nudgeDown + keyPulseTick
			return nil
		} else {
			e.nudgeHeld = false
		}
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
	if code == 0x0F && e.menu == nil {
		next := (e.table + 1) % TableCount
		if e.m.Selector != nil {
			next = (e.table/4)*4 + (e.table+1)%4
		}
		e.SetTable(next, e.now)
		return
	}
	if code == 0x1C && !e.ended && e.m != e.menu {
		// Enter, as in Fantasies: starts a game for one player in the
		// attract mode (F1) and takes the letter in the high score entry
		// (the nudge key)
		switch e.m.DataByte("game_state") & 0x0F {
		case 2:
			code = 0x3B
		case 7:
			code = e.m.BindingCode("key_nudge")
		}
	}
	if e.ended {
		return
	}
	if e.intro {
		e.skipIntro = true
		return
	}
	if e.clip {
		e.skipClip = true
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
	if e.intro {
		return e.ticks, ModeStartup, uint32(e.table), false
	}
	if e.m == e.menu {
		return e.ticks, ModeMenu, uint32(e.table), false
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

// pointer is the mouse driver's own cursor, drawn over the 640-pixel
// screens (the history lists show it with int 33h AX=1): '#' white,
// '.' black.
var pointer = []string{
	".",
	"..",
	".#.",
	".##.",
	".###.",
	".####.",
	".#####.",
	".######.",
	".#######.",
	".####....",
	".#..#.",
	"..  .#.",
	"     .#.",
	"      ..",
}

func drawPointer(img *image.RGBA, px, py int) {
	for dy, row := range pointer {
		for dx, ch := range row {
			x, y := px+dx, py+dy
			if ch == ' ' || !(image.Point{x, y}.In(img.Rect)) {
				continue
			}
			v := uint8(0)
			if ch == '#' {
				v = 0xFF
			}
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = v, v, v, 0xFF
		}
	}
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

// Music is the M mode.
func (e *Engine) Music() music.Mode { return e.music }

// SetMusic sets the M mode.
func (e *Engine) SetMusic(m music.Mode) { e.music = m }

// applyMusic hands the M mode to the sound driver.
func (e *Engine) applyMusic() {
	e.m.Sound.MusicOff = !e.music.Background()
	e.m.Sound.Mute = !e.music.JinglesOn()
}

// readOptions sees a table read DDPCOPTN.BIN. Its music option "off" would
// stop PD.EXE from asking for any music, jingles too, so the table always
// reads "on" and the option picks the M mode instead: off is effects only;
// on brings the music back if it was.
func (e *Engine) readOptions(name string, data []byte) {
	if name != "DDPCOPTN.BIN" || len(data) < 2 {
		return
	}
	switch data[1] {
	case 2:
		e.music = music.Effects
	case 1:
		if e.music == music.Effects {
			e.music = music.All
		}
	}
	data[1] = 1
}

// mix adds b's 16-bit samples onto a's, clipped.
func mix(a, b []byte) {
	for i := 0; i+1 < len(a) && i+1 < len(b); i += 2 {
		v := int(int16(uint16(a[i])|uint16(a[i+1])<<8)) + int(int16(uint16(b[i])|uint16(b[i+1])<<8))
		v = max(-32768, min(32767, v))
		a[i], a[i+1] = byte(v), byte(v>>8)
	}
}
