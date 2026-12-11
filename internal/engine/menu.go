package engine

import (
	"fmt"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"
	"os"
	"path/filepath"
	"pinballdreams/internal/fli"
	"strconv"
	"strings"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/gamedata"
)

// LoadMenu starts the Deluxe menu (DELUXE/DDPCMAIN.EXE in data). The menu
// runs the tables itself: its exec of PD.EXE or PD2.EXE runs that table on
// the same goroutine, and the menu goes on when the table quits.
func LoadMenu(progs Programs, data string, ns int64) (*Engine, error) {
	dir, err := gamedata.FindFile(data, "DELUXE")
	if err != nil {
		return nil, err
	}
	path, err := gamedata.FindFile(dir, "DDPCMAIN.EXE")
	if err != nil {
		return nil, err
	}
	m, err := dos.LoadArgs(path, progs.Menu, "")
	if err != nil {
		return nil, err
	}
	m.Sound = dos.NewSound()
	m.Saves, m.OnSave = progs.Saves, progs.OnSave
	m.Mouse.Present = true
	e := &Engine{progs: progs, data: data, pulses: map[uint8]int{}, menu: m}
	// the CD's audio tracks (the intro's music), from the GOG install's
	// MUSIC folder; none without it
	if dir, err := gamedata.FindFile(data, "MUSIC"); err == nil {
		if disc, err := cdaudio.Open(dir, cdDataSectors); err == nil {
			e.cd = cdaudio.NewPlayer(disc, SampleRate)
		}
	}
	m.Exec = e.exec
	e.launch(m, ns)
	return e, nil
}

// cdDataSectors is the data track's length on the GOG CD image (the audio
// tracks follow it).
const cdDataSectors = 28480

// exec is the menu's int 21h 4Bh: the tables, the intro (DDPCINTR, run
// like them when the build has it) and the clips (DDFLIPLY, played by
// internal/fli).
func (e *Engine) exec(menu *dos.Machine, path, tail string) error {
	var prog dos.Program
	base := 0
	switch strings.ToUpper(filepath.Base(path)) {
	case "PD.EXE":
		prog = e.progs.PD
	case "PD2.EXE":
		prog, base = e.progs.PD2, 4
	case "DDFLIPLY.EXE":
		e.playClips(menu, filepath.Dir(path), strings.TrimSpace(tail))
		return nil
	case "DDPCINTR.EXE":
		if e.progs.Intro.New == nil {
			return nil
		}
		m, err := dos.LoadArgs(path, e.progs.Intro, tail)
		if err != nil {
			return err
		}
		m.Sound = menu.Sound
		m.CD = e.cd
		e.runChild(menu, m)
		if e.cd != nil {
			e.cd.Stop()
		}
		return nil
	default:
		return nil
	}
	m, err := e.loadTable(path, prog, tail)
	if err != nil {
		return err
	}
	n, _ := strconv.Atoi(strings.TrimSpace(tail))
	e.table = base + n%4
	e.runChild(menu, m)
	return nil
}

// runChild runs m in the menu's place until it exits.
func (e *Engine) runChild(menu, m *dos.Machine) {
	m.OnFrame = e.handshake
	e.m = m
	if why, err := m.Run(); err != nil || os.Getenv("PD_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "%s stopped at frame %d: %s %v\n", "child", m.Frame, why, err)
	}
	e.m = menu
	clear(e.pulses)
	e.nudgeHeld, e.nudgeUp = false, 0
	if e.quit {
		menu.Stop()
	}
}

// clipNames are DDFLIPLY's: its argument 1-8 is the table's clip, 0 the
// intro's parts.
var clipNames = map[string][]string{
	"0": {"SPIN21ST.FLI", "INTRO_P1.FLI", "INTRO_P2.FLI", "INTRO_P3.FLI"},
	"1": {"IGNITION.FLI"}, "2": {"STEELWHL.FLI"}, "3": {"BEATBOX.FLI"}, "4": {"NIGHTMRE.FLI"},
	"5": {"NEPTUNE.FLI"}, "6": {"SAFARI.FLI"}, "7": {"REVENGE.FLI"}, "8": {"STALLTRN.FLI"},
}

// playClips shows the clips for arg on the menu's screen (mode 13h), at
// each clip's own speed; a key or a click skips the rest.
func (e *Engine) playClips(menu *dos.Machine, dir, arg string) {
	v := menu.VGA
	e.clip, e.skipClip = true, false
	defer func() { e.clip = false }()
	for _, name := range clipNames[arg] {
		p, err := gamedata.FindFile(dir, name)
		if err != nil {
			continue
		}
		a, err := fli.Open(p)
		if err != nil {
			continue
		}
		v.Mode13()
		for {
			ok, err := a.Next()
			if !ok || err != nil {
				break
			}
			for i, c := range a.Palette {
				v.DAC[i] = c
			}
			for i, px := range a.Pixels {
				v.Planes[i&3][i>>2] = px
			}
			for t := 0; t < a.Speed; t++ {
				if !e.handshake(menu) {
					menu.Stop()
				}
				if e.skipClip {
					return
				}
			}
		}
	}
}

// InMenu tells whether the menu runs now (not a table).
func (e *Engine) InMenu() bool { return !e.ended && e.menu != nil && e.m == e.menu }

// MouseMove moves the menu's mouse pointer by dy host pixels; the menu
// scrolls when the pointer reaches the top or bottom edge.
func (e *Engine) MouseMove(dx, dy int) {
	switch {
	case e.InMenu():
		e.m.Mouse.Move(dx, dy)
	case e.MousePlunger():
		// pulling the mouse back pulls the plunger, as in Fantasies
		e.mousePull = max(0, min(mousePullMax, e.mousePull+dy))
		e.mouseHeld = true
	}
}

// Click presses the menu's left mouse button for a few frames.
func (e *Engine) Click() {
	if e.clip {
		e.skipClip = true
		return
	}
	if _, ok := e.m.Prog.Names["show_intro"]; ok && !e.ended {
		e.Key(0x39) // the intro ends on any key
		return
	}
	switch {
	case e.InMenu():
		e.m.Mouse.Buttons |= 1
		e.clickFrames = keyPulseTick
	case e.MousePlunger():
		// a click lets the plunger go
		e.mousePull = 0
	}
}

// mousePullMax caps how far back the mouse counts (host counts), so that
// a short move forward lets the plunger go.
const mousePullMax = 64

// MousePlunger tells whether the mouse works the plunger now: a ball
// waits in the plunger lane (game state 3).
func (e *Engine) MousePlunger() bool {
	return !e.ended && e.m != e.menu && e.m.DataByte("game_state")&0x0F == 3
}

// mousePlunger holds the plunger key while the mouse is pulled back, as
// Fantasies does: the game pulls a step a frame while the key is down (the
// mouse cannot pull faster) and shoots when it goes up, on a click or when
// the mouse goes forward again.
func (e *Engine) mousePlunger() {
	if !e.mouseHeld {
		return
	}
	if !e.MousePlunger() {
		e.mouseHeld, e.mousePull = false, 0
		return
	}
	down := e.mousePull > 0
	e.m.SetBinding("key_plunger", down)
	if !down {
		e.mouseHeld = false
	}
}
