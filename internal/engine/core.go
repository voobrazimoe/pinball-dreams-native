package engine

import (
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/headphones"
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
	turn        options.TurnControl // for a monitor on its side
	scrolls     bool                // the view before the turn
	headphones  options.HeadphonesControl
	stereo      headphones.Mixer
	notice      overlay.Notice
	noticeFrame *image.RGBA
	now         int64
	wholeTable  bool   // V: the whole table instead of the scrolled part
	tallHost    bool   // the host's screen is upright: always the whole table
	pad         uint32 // the gamepad buttons that are down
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
	first, tables := 0, TableCount
	if id != 0 {
		first, tables = (id-1)*4, 4
	}
	progs.suspends, progs.resume = state != "", takeSuspended(state, first, tables)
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
	if progs.resume != nil {
		table = progs.resume.Table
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
	core.turn = options.NewTurnControl(state)
	core.turn.Saved = core.turned
	core.headphones = options.NewHeadphonesControl(state)
	if e.menu != nil {
		e.menu.CRT = &core.crt
		e.menu.Turn = &core.turn
		e.menu.Headphones = &core.headphones
	}
	core.wholeTable = state != "" && options.LoadView(state)
	core.showView()
	return core
}

// Next is the host clock of the next frame, for hosts that sleep until it.
func (c *Core) Next() int64 { return c.e.next() }

// Close of a running game quits it; of a suspended one, when the system ends
// the app in the background, keeps it for the next launch.
func (c *Core) Close() error {
	if !c.e.Suspended {
		removeSuspended(c.state)
	}
	c.e.Destroy()
	return nil
}
func (c *Core) Suspend() error {
	if c.e.Suspended {
		return nil
	}
	c.e.releaseInput()
	c.pad = 0
	c.e.pauseForFocus()
	saveSuspended(c.state, c.e.suspendedGame())
	c.e.Suspended = true
	return nil
}
func (c *Core) Resume(ns int64) error {
	c.e.Advance(ns, nil) // re-anchors the clock while suspended
	if c.e.Suspended {
		removeSuspended(c.state) // the game goes on in this process
	}
	c.e.Suspended = false
	return nil
}
func (c *Core) SetAction(a uint32, down bool) error { return c.e.SetAction(Action(a), down) }
func (c *Core) Release()                            {}
func (c *Core) PlungerDelta(d int32)                { c.e.MouseMove(0, int(d)) }

// MouseDelta moves the menu's pointer; hosts that have both axes call it
// instead of PlungerDelta.
func (c *Core) MouseDelta(dx, dy int32) { c.e.MouseMove(int(dx), int(dy)) }
func (c *Core) PlungerTarget(t int32)   { c.e.PullPlunger(int(t)) }
func (c *Core) PlungerFire()            { c.e.Click() }

// Pointer is a finger on the frame, at a pixel of it.
func (c *Core) Pointer(phase, x, y int32) { c.e.Touch(int(phase), int(x), int(y)) }

// SetPresentation is for hosts with an upright screen: they always show the
// whole table, whatever V has picked.
func (c *Core) SetPresentation(full bool) {
	c.tallHost = full
	c.showView()
}
func (c *Core) Frame() *image.RGBA {
	return c.notice.Over(&c.noticeFrame, c.e.Frame(), c.now)
}
func (c *Core) Advance(ns int64, pcm func([]byte) error) error {
	c.now = ns
	c.e.Advance(ns, func(p []byte) {
		c.stereo.On = c.headphones.On
		c.stereo.Process(p)
		pcm(p)
	})
	return nil
}
func (c *Core) State() hostabi.State {
	t, m, tb, quit := c.e.State()
	return hostabi.State{Tick: t, Mode: m, Table: tb, Suspended: c.e.Suspended, Done: quit, MouseActive: c.e.InMenu() || c.e.MousePlunger(), Pointer: c.e.PointerMenu(), CRT: c.displayCRT()}
}
