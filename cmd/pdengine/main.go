//go:build recomp

// Command pdengine is the engine library the native hosts link
// (-buildmode=c-archive or c-shared). The ABI and the hosts are shared with
// Pinball Fantasies (trilogy module); this package only plugs the Dreams
// engine in. This build runs the translated game (build tag recomp, see
// docs/recomp.md) and stays private.
package main

import (
	"image"
	"os"
	"path/filepath"
	"strconv"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/x86"
)

var programs = engine.Programs{
	PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
	PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
}

// the table played last is kept in the state folder
func savedTable(state string) int {
	b, err := os.ReadFile(filepath.Join(state, "table.txt"))
	if err != nil {
		return 0
	}
	n, err := strconv.Atoi(string(b))
	if err != nil || n < 0 || n >= engine.TableCount {
		return 0
	}
	return n
}

func saveTable(state string, n int) {
	os.WriteFile(filepath.Join(state, "table.txt"), []byte(strconv.Itoa(n)), 0o600)
}

// core adapts engine.Engine to the shared ABI.
type core struct {
	e     *engine.Engine
	state string
}

func (c *core) Close() error   { c.e.Destroy(); return nil }
func (c *core) Suspend() error { c.e.Suspended = true; return nil }
func (c *core) Resume(ns int64) error {
	c.e.Advance(ns, nil) // re-anchors the clock while suspended
	c.e.Suspended = false
	return nil
}
func (c *core) SetAction(a uint32, down bool) error { return c.e.SetAction(engine.Action(a), down) }
func (c *core) Key(code uint8) {
	before := c.e.Table()
	c.e.Key(code)
	if t := c.e.Table(); t != before {
		saveTable(c.state, t)
	}
}
func (c *core) Release()             {}
func (c *core) PlungerDelta(int32)   {}
func (c *core) PlungerTarget(int32)  {}
func (c *core) PlungerFire()         {}
func (c *core) SetCRTSupport(bool)   {}
func (c *core) SetPresentation(bool) {}
func (c *core) Frame() *image.RGBA   { return c.e.Frame() }
func (c *core) Advance(ns int64, pcm func([]byte) error) error {
	c.e.Advance(ns, func(p []byte) { pcm(p) })
	return nil
}
func (c *core) State() hostabi.State {
	t, m, tb, quit := c.e.State()
	return hostabi.State{Tick: t, Mode: m, Table: tb, Suspended: c.e.Suspended, Done: quit}
}

// Gamepad: shoulders and triggers are the flippers, A or Down the plunger,
// B or Y a nudge, Start the first player's game, Back Esc.
func (c *core) Gamepad(kind, a, b int) error {
	if kind == 1 {
		act := engine.Left
		if a == 5 {
			act = engine.Right
		}
		return c.e.SetAction(act, b > 8000)
	}
	if kind != 0 {
		return nil
	}
	down := b != 0
	switch a {
	case 9, 15:
		c.e.SetAction(engine.Left, down)
	case 10, 16:
		c.e.SetAction(engine.Right, down)
	case 0, 12:
		c.e.SetAction(engine.Spring, down)
	case 1, 3:
		c.e.SetAction(engine.Tilt, down)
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

func init() {
	hostabi.Register(func(data, state string, ns int64) (hostabi.Core, error) {
		e, err := engine.Load(programs, data, savedTable(state), ns)
		if err != nil {
			return nil, err
		}
		return &core{e: e, state: state}, nil
	})
}

func main() {}
