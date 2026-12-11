//go:build recomp

package engine

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

// gameWithOptions links the game files into a new folder and writes
// DDPCOPTN.BIN there, or leaves it out when opts is nil.
func gameWithOptions(t *testing.T, dir string, opts []byte) string {
	out := t.TempDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "DELUXE" {
			if err := os.Symlink(filepath.Join(dir, e.Name()), filepath.Join(out, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	deluxe := filepath.Join(out, "DELUXE")
	os.Mkdir(deluxe, 0o755)
	files, _ := os.ReadDir(filepath.Join(dir, "DELUXE"))
	for _, f := range files {
		if f.Name() != "DDPCOPTN.BIN" {
			os.Symlink(filepath.Join(dir, "DELUXE", f.Name()), filepath.Join(deluxe, f.Name()))
		}
	}
	if opts != nil {
		if err := os.WriteFile(filepath.Join(deluxe, "DDPCOPTN.BIN"), opts, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// The flipper actions follow the options' bindings: Shift by default,
// both Ctrl keys in the file the game ships with.
func TestFlippersFollowOptions(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
	shipped := []byte{1, 1, 2, 1, 0x03, 0x20, 0x13, 0x20, 0x07, 0x02, 0x1A, 0x01, 2}
	for _, c := range []struct {
		name string
		opts []byte
	}{{"defaults", nil}, {"shipped", shipped}} {
		for _, table := range []int{0, 4} {
			e, err := Load(progs, gameWithOptions(t, dir, c.opts), table, 0)
			if err != nil {
				t.Fatal(err)
			}
			sec := int64(1e9)
			now := int64(0)
			run := func(d int64) {
				for end := now + d; now < end; now += sec / 100 {
					e.Advance(now, nil)
				}
			}
			run(2 * sec)
			e.Key(0x3B) // F1
			run(8 * sec)
			e.SetAction(Spring, true)
			run(sec * 3 / 2)
			e.SetAction(Spring, false)
			run(sec)
			for _, s := range []struct {
				a Action
				v string
			}{{Left, "left_flipper_angle"}, {Right, "right_flipper_angle"}} {
				e.SetAction(s.a, true)
				run(sec / 4)
				up := e.m.C.RW(e.m.DataSeg, e.m.Prog.Vars[s.v])
				e.SetAction(s.a, false)
				run(sec / 2)
				down := e.m.C.RW(e.m.DataSeg, e.m.Prog.Vars[s.v])
				if up <= down {
					t.Errorf("%s table %d: %s %d held, %d released", c.name, table, s.v, up, down)
				}
			}
			e.Destroy()
		}
	}
}

// Enter starts a game in the attract mode, as F1 does; the nudge binding
// gives its make code for the high score entry.
func TestEnterStartsGame(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
	e, err := Load(progs, dir, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := int64(0)
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			e.Advance(now, nil)
		}
	}
	run(2 * sec)
	if _, mode, _, _ := e.State(); mode != ModeAttract {
		t.Fatalf("mode %d, want attract", mode)
	}
	w := e.m.C.RW(e.m.DataSeg, pd.Vars["key_nudge"])
	if code := e.m.BindingCode("key_nudge"); code>>3 != uint8(w) || uint8(w>>8) != 1<<(code&7) {
		t.Errorf("nudge binding %04X gives make code %02X", w, code)
	}
	e.Key(0x1C)
	// the ball comes at once (quick serve): in the plunger lane within a
	// second, flippers live, while the serve jingle plays
	run(sec)
	state := func() uint8 { return e.m.DataByte("game_state") & 0x0F }
	if state() != 3 || e.m.DataByte("flippers_off") != 0 {
		t.Fatalf("1 s after Enter: state %d, flippers_off %02X", state(), e.m.DataByte("flippers_off"))
	}
	e.SetAction(Spring, true)
	run(sec)
	e.SetAction(Spring, false)
	run(3 * sec)
	if _, mode, _, _ := e.State(); mode != ModePlaying || state() != 5 {
		t.Fatalf("after the plunger: mode %d state %d, want the ball in play", mode, state())
	}
	// M cycles jingles only, effects only, music and jingles (the Core
	// handles it, as it shows the mode's name)
	c := &Core{e: e}
	for _, w := range []struct{ off, mute bool }{{true, false}, {true, true}, {false, false}} {
		c.Key(0x32)
		run(sec / 10)
		if e.m.Sound.MusicOff != w.off || e.m.Sound.Mute != w.mute {
			t.Fatalf("after M: music off %v, mute %v; want %v, %v", e.m.Sound.MusicOff, e.m.Sound.Mute, w.off, w.mute)
		}
	}
	if !c.notice.Active(c.now) {
		t.Fatal("no notice for M")
	}
}

// The options screen's music "off" (DDPCOPTN.BIN byte 1 = 2) starts the
// table at effects only, and the table still gets "on" so that M can
// bring the music back.
func TestMusicOptionOff(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
	opts := append([]byte(nil), 0x01, 0x02, 0x02, 0x01, 0x05, 0x04, 0x06, 0x40, 0x07, 0x02, 0x1A, 0x01, 0x01)
	e, err := Load(progs, gameWithOptions(t, dir, opts), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := int64(0)
	for until := now + 2*sec; now < until; now += sec / 100 {
		e.Advance(now, nil)
	}
	if e.Music() != music.Effects || !e.m.Sound.Mute {
		t.Fatalf("music option off: mode %v", e.Music())
	}
	if b := e.m.C.RB(e.m.DataSeg, e.m.Prog.Vars["options"]+1); b != 1 {
		t.Fatalf("the table's music option is %d, want 1 (on)", b)
	}
	e.SetMusic(music.Effects.Next()) // M
	for until := now + sec/10; now < until; now += sec / 100 {
		e.Advance(now, nil)
	}
	if e.m.Sound.MusicOff || e.m.Sound.Mute {
		t.Fatalf("music does not come back after the option's off: %v %v %v", e.Music(), e.m.Sound.MusicOff, e.m.Sound.Mute)
	}
}

// The mouse works the plunger while a ball waits in the lane: pulled back
// it pulls, a click shoots.
func TestMousePlunger(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
	e, err := Load(progs, dir, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := int64(0)
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			e.Advance(now, nil)
		}
	}
	run(2 * sec)
	e.Key(0x1C)
	run(sec)
	if !e.MousePlunger() {
		t.Fatal("no ball in the lane for the mouse")
	}
	e.MouseMove(0, 40)
	run(sec / 2)
	if pull := e.m.C.RW(e.m.DataSeg, pd.Vars["plunger_pull"]); pull == 0 {
		t.Fatal("the mouse did not pull the plunger")
	}
	e.Click()
	run(3 * sec)
	if s := e.m.DataByte("game_state") & 0x0F; s != 5 {
		t.Fatalf("after the click: state %d, want the ball in play", s)
	}
}

// S during play cycles the CRT profiles (where the host draws them), saves
// the choice in settings.ini and shows its name; in the attract mode S does
// nothing to them.
func TestSCyclesCRT(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
	state := t.TempDir()
	c, err := LoadCore(progs, dir, state, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetCRTSupport(true)
	sec := int64(1e9)
	now := int64(0)
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			c.Advance(now, func([]byte) error { return nil })
		}
	}
	run(2 * sec)
	c.Key(0x1F)
	run(sec / 10)
	if c.State().CRT != 0 {
		t.Fatal("S in the attract mode changed the CRT profile")
	}
	c.Key(0x1C) // Enter: a game
	run(sec)
	plain := append([]byte(nil), c.e.Frame().Pix...)
	c.Key(0x1F)
	run(sec / 10)
	if c.State().CRT != 1 {
		t.Fatalf("CRT %d after S, want 1", c.State().CRT)
	}
	if b, _ := os.ReadFile(filepath.Join(state, "settings.ini")); !strings.Contains(string(b), "crt=lottes") {
		t.Fatalf("settings.ini %q", b)
	}
	if f := c.Frame(); string(f.Pix[:4*320*12]) == string(plain[:4*320*12]) {
		t.Fatal("no name shown over the frame")
	}
	c.SetCRTSupport(false)
	if c.State().CRT != 0 {
		t.Fatal("CRT reported without the host's shader")
	}
}
