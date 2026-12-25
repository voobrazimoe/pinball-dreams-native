package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/cdaudio"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
)

// LoadMenu starts the Deluxe menu from imported data or a CD folder. It
// launches a table on the same goroutine and resumes when the table quits.
func LoadMenu(progs Programs, data string, ns int64) (*Engine, error) {
	dir, err := assets.FindFile(data, "DELUXE")
	if err != nil {
		return nil, err
	}
	path, err := assets.Find(dir, "DDPCMAIN.EXE")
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
	e := &Engine{progs: progs, data: data, pulses: map[uint8]int{}, menu: m, resume: progs.resume}
	// the CD's audio tracks (the intro's music), from the GOG install's
	// MUSIC folder; none without it
	if dir, err := assets.FindFile(data, "MUSIC"); err == nil {
		if disc, err := cdaudio.Open(dir, cdDataSectors); err == nil {
			e.cd = cdaudio.NewPlayer(disc, SampleRate)
		}
	}
	m.Exec = e.exec
	m.Resume = func() bool { return e.resumeChild(m) }
	e.launch(m, ns)
	return e, nil
}

// cdDataSectors is the data track's length on the GOG CD image (the audio
// tracks follow it).
const cdDataSectors = 28480

// exec receives DOS command names as dispatch keys. The intro and clips
// are native players and never launch a DOS child.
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
		if e.progs.Intro {
			e.playIntro(menu, filepath.Dir(path), strings.TrimSpace(tail))
		}
		return nil
	default:
		return nil
	}
	path, err := assets.Find(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return err
	}
	n, _ := strconv.Atoi(strings.TrimSpace(tail))
	table := base + n%4
	m, err := e.loadTable(path, prog, tail, table)
	if err != nil {
		return err
	}
	e.table = table
	e.runChild(menu, m)
	return nil
}

// runChild runs m in the menu's place until it exits.
func (e *Engine) runChild(menu, m *dos.Machine) {
	// a key that goes up while the table runs would stay down in the menu
	e.releaseKeys(menu)
	m.OnFrame = e.handshake
	e.m = m
	if why, err := m.Run(); err != nil || os.Getenv("PD_DEBUG") != "" {
		fmt.Fprintf(os.Stderr, "%s stopped at frame %d: %s %v\n", "child", m.Frame, why, err)
	}
	e.m, e.last, e.pauseDue = menu, nil, false
	clear(e.pulses)
	e.nudgeHeld, e.nudgeUp = false, 0
	if e.quit {
		menu.Stop()
	}
}

// InMenu tells whether the menu runs now (not a table).
func (e *Engine) InMenu() bool { return !e.ended && !e.intro && e.menu != nil && e.m == e.menu }
