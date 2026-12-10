package engine

import (
	"path/filepath"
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
	m.Exec = e.exec
	e.launch(m, ns)
	return e, nil
}

// exec is the menu's int 21h 4Bh. The intro (DDPCINTR) and the table
// clips (DDFLIPLY) are not run yet; they report success.
func (e *Engine) exec(menu *dos.Machine, path, tail string) error {
	var prog dos.Program
	base := 0
	switch strings.ToUpper(filepath.Base(path)) {
	case "PD.EXE":
		prog = e.progs.PD
	case "PD2.EXE":
		prog, base = e.progs.PD2, 4
	default:
		return nil
	}
	m, err := e.loadTable(path, prog, tail)
	if err != nil {
		return err
	}
	n, _ := strconv.Atoi(strings.TrimSpace(tail))
	e.table = base + n%4
	m.OnFrame = e.handshake
	e.m = m
	m.Run()
	e.m = menu
	clear(e.pulses)
	e.nudgeHeld, e.nudgeUp = false, 0
	if e.quit {
		menu.Stop()
	}
	return nil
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
