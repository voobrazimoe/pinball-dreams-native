package engine

import (
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/overlay"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/storage"

	"pinballdreams/internal/install"
	"pinballdreams/internal/options"
)

// the table played last is kept in the state folder
func savedTable(state string) int {
	b, err := os.ReadFile(filepath.Join(state, "table.txt"))
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(string(b))
	if err != nil || n < 0 || n >= TableCount {
		return 0
	}
	return n
}

func saveTable(state string, n int) {
	if state == "" {
		return
	}
	os.WriteFile(filepath.Join(state, "table.txt"), []byte(strconv.Itoa(n)), 0o600)
}

// Core adapts Engine to the shared trilogy host interface (hostabi.Core),
// keeping the table played last in the state folder.
type Core struct {
	e     *Engine
	state string
	// CRT: the profile from settings.ini, drawn where the host has its GPU
	// shader; S cycles it during play, as in Fantasies, and its name shows
	// for a moment
	crt         options.CRTControl
	notice      overlay.Notice
	noticeFrame *image.RGBA
	now         int64
	seed        string // the game's DELUXE folder, for the options record
}

// LoadCore starts the edition's selector, or the last table when the
// selector is disabled. A standalone import has only four table slots.
func LoadCore(progs Programs, data, state string, ns int64) (*Core, error) {
	id := install.Standalone(data)
	if id != 0 && state != "" {
		state = filepath.Join(state, "DOS"+strconv.Itoa(id))
		if err := os.MkdirAll(state, 0700); err != nil {
			return nil, err
		}
	}
	if progs.Saves == "" {
		progs.Saves = state // flat beside fullscreen.cfg, as in Fantasies
	}
	if progs.OnSave == nil && state != "" && storage.Launched() {
		// the options screen saved DDPCOPTN.BIN: the launcher sees it
		progs.OnSave = func(path string) {
			if strings.EqualFold(filepath.Base(path), options.Name) {
				options.ToLauncher(state)
			}
		}
	}
	table := savedTable(state)
	if id != 0 {
		if os.Getenv("PD_MENU") != "off" {
			e, err := loadStandalone(progs, data, id, ns)
			if err != nil {
				return nil, err
			}
			return newCore(e, data, state, ns), nil
		}
		table = (id-1)*4 + table%4
	} else if (progs.Menu.Run != nil || progs.Menu.New != nil) && os.Getenv("PD_MENU") != "off" {
		if e, err := LoadMenu(progs, data, ns); err == nil {
			return newCore(e, data, state, ns), nil
		}
	}
	e, err := Load(progs, data, table, ns)
	if err != nil {
		return nil, err
	}
	return newCore(e, data, state, ns), nil
}

func newCore(e *Engine, data, state string, ns int64) *Core {
	e.SetMusic(options.LoadMusic(state))
	core := &Core{e: e, state: state, crt: options.CRTControl{State: state, Profile: options.LoadCRT(state)}, now: ns, seed: filepath.Join(data, "DELUXE")}
	if e.menu != nil {
		e.menu.CRT = &core.crt
	}
	return core
}

// Next is the host clock of the next frame, for hosts that sleep until it.
func (c *Core) Next() int64 { return c.e.next() }

func (c *Core) Close() error   { c.e.Destroy(); return nil }
func (c *Core) Suspend() error { c.e.Suspended = true; return nil }
func (c *Core) Resume(ns int64) error {
	c.e.Advance(ns, nil) // re-anchors the clock while suspended
	c.e.Suspended = false
	return nil
}
func (c *Core) SetAction(a uint32, down bool) error { return c.e.SetAction(Action(a), down) }
func (c *Core) Key(code uint8) {
	if code == 0x1F && c.crt.Supported && c.e.Playing() {
		next := (c.crt.Profile + 1) % uint32(len(options.CRTNames))
		if err := c.crt.Save(next); err != nil {
			c.notice.Show("COULD NOT SAVE CRT", c.now)
		} else {
			c.notice.Show("CRT "+options.CRTNames[next], c.now)
		}
		return
	}
	if code == 0x32 && c.e.Playing() {
		// M cycles music and jingles, jingles only, effects only, as in
		// Fantasies (in the high score entry it stays a letter)
		m := c.e.Music().Next()
		c.e.SetMusic(m)
		if c.state != "" {
			options.SaveMusic(c.state, c.seed, m)
		}
		c.notice.Show(m.Notice(), c.now)
		return
	}
	before := c.e.Table()
	c.e.Key(code)
	if t := c.e.Table(); t != before {
		saveTable(c.state, t)
	}
}
func (c *Core) Release()             {}
func (c *Core) PlungerDelta(d int32) { c.e.MouseMove(0, int(d)) }

// MouseDelta moves the menu's pointer; hosts that have both axes call it
// instead of PlungerDelta.
func (c *Core) MouseDelta(dx, dy int32) { c.e.MouseMove(int(dx), int(dy)) }
func (c *Core) PlungerTarget(int32)     {}
func (c *Core) PlungerFire()            { c.e.Click() }
func (c *Core) SetCRTSupport(ok bool)   { c.crt.Supported = ok }
func (c *Core) SetPresentation(bool)    {}
func (c *Core) Frame() *image.RGBA {
	return c.notice.Over(&c.noticeFrame, c.e.Frame(), c.now)
}
func (c *Core) Advance(ns int64, pcm func([]byte) error) error {
	c.now = ns
	c.e.Advance(ns, func(p []byte) { pcm(p) })
	return nil
}
func (c *Core) State() hostabi.State {
	t, m, tb, quit := c.e.State()
	return hostabi.State{Tick: t, Mode: m, Table: tb, Suspended: c.e.Suspended, Done: quit, MouseActive: c.e.InMenu() || c.e.MousePlunger(), CRT: c.displayCRT()}
}

// Gamepad: shoulders and triggers are the flippers, A or Down the plunger,
// B or Y a nudge, Start the first player's game, Back Esc.
func (c *Core) Gamepad(kind, a, b int) error {
	if kind == 1 {
		act := Left
		if a == 5 {
			act = Right
		}
		return c.e.SetAction(act, b > 8000)
	}
	if kind != 0 {
		return nil
	}
	down := b != 0
	switch a {
	case 9, 15:
		c.e.SetAction(Left, down)
	case 10, 16:
		c.e.SetAction(Right, down)
	case 0, 12:
		c.e.SetAction(Spring, down)
	case 1, 3:
		c.e.SetAction(Tilt, down)
	case 6:
		if down {
			c.e.Key(0x3B)
		}
	case 4:
		if down {
			c.e.Key(0x01)
		}
	}
	return nil
}

// displayCRT is the saved profile where the host draws CRT, else off.
func (c *Core) displayCRT() uint32 {
	if !c.crt.Supported {
		return 0
	}
	return c.crt.Profile
}
