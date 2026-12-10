package engine

import (
	"image"
	"os"
	"path/filepath"
	"strconv"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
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
	os.WriteFile(filepath.Join(state, "table.txt"), []byte(strconv.Itoa(n)), 0o600)
}

// Core adapts Engine to the shared trilogy host interface (hostabi.Core),
// keeping the table played last in the state folder.
type Core struct {
	e     *Engine
	state string
}

// LoadCore starts the Deluxe menu when the build has it and the game has
// DELUXE, else the table played last of the game in data.
func LoadCore(progs Programs, data, state string, ns int64) (*Core, error) {
	if progs.Saves == "" && state != "" {
		progs.Saves = filepath.Join(state, "saves")
	}
	if progs.Menu.New != nil && os.Getenv("PD_MENU") != "off" {
		if e, err := LoadMenu(progs, data, ns); err == nil {
			return &Core{e: e, state: state}, nil
		}
	}
	e, err := Load(progs, data, savedTable(state), ns)
	if err != nil {
		return nil, err
	}
	return &Core{e: e, state: state}, nil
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
func (c *Core) SetCRTSupport(bool)      {}
func (c *Core) SetPresentation(bool)    {}
func (c *Core) Frame() *image.RGBA      { return c.e.Frame() }
func (c *Core) Advance(ns int64, pcm func([]byte) error) error {
	c.e.Advance(ns, func(p []byte) { pcm(p) })
	return nil
}
func (c *Core) State() hostabi.State {
	t, m, tb, quit := c.e.State()
	return hostabi.State{Tick: t, Mode: m, Table: tb, Suspended: c.e.Suspended, Done: quit, MouseActive: c.e.InMenu() || c.e.MousePlunger()}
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
