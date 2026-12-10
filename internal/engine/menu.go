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
