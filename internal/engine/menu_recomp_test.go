//go:build recomp

package engine

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"pinballdreams/build/gen/intro"
	"pinballdreams/build/gen/menu"
	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

// The menu starts a table on F2, and comes back when the table quits.
func TestMenuRunsTable(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:   dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2:  dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
		Menu: dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment},
	}
	progs.Saves = t.TempDir()
	const epoch = 123456789 * int64(1e9)
	e, err := LoadMenu(progs, dir, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := epoch
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			if e.clip {
				e.Click() // skip the clips (intro, table)
			}
			e.Advance(now, nil)
		}
	}
	shot := func(name string) {
		if os.Getenv("PD_SHOTS") == "" {
			return
		}
		f, _ := os.Create("../../build/" + name + ".png")
		png.Encode(f, e.Frame())
		f.Close()
	}
	mode := func() uint32 { _, m, _, _ := e.State(); return m }
	// the menu starts with the intro clip (DDFLIPLY 0); a click skips it
	for i := 0; i < 100 && !e.clip; i++ {
		e.Advance(now, nil)
		now += sec / 100
	}
	if !e.clip {
		t.Fatal("no intro clip at start")
	}
	shot("intro")
	run(6 * sec)
	shot("menu")
	if m := mode(); m != ModeMenu {
		t.Fatalf("mode %d, want the menu", m)
	}
	// the pointer at the bottom edge scrolls the menu down
	scroll := func() uint16 { return e.m.C.RW(e.m.DataSeg, menu.Vars["scroll_pos"]) }
	before := scroll()
	e.MouseMove(0, 1000)
	run(3 * sec)
	shot("menu_scrolled")
	if scroll() <= before {
		t.Fatalf("pointer at the bottom: scroll %d, was %d", scroll(), before)
	}
	e.MouseMove(0, -1000)
	run(3 * sec)
	// the right flipper moves the pointer down too, and scrolls at the edge
	top := scroll()
	e.SetAction(Right, true)
	run(3 * sec)
	e.SetAction(Right, false)
	if scroll() <= top {
		t.Fatalf("right flipper held: scroll %d, was %d", scroll(), top)
	}
	e.SetAction(Left, true)
	run(4 * sec)
	e.SetAction(Left, false)
	if scroll() >= top+1 && top != 0 {
		t.Logf("left flipper held: scroll %d", scroll())
	}
	if scroll() >= before+1 && scroll() != 0 {
		t.Logf("pointer at the top: scroll %d", scroll())
	}
	e.Key(0x3C) // F2: Steel Wheel
	run(10 * sec)
	shot("menu_table")
	if m := mode(); m == ModeMenu || e.Table() != 1 {
		t.Fatalf("after F2: mode %d table %d", m, e.Table())
	}
	for _, k := range []uint8{0x01, 0x15} { // Esc, then Y
		e.Key(k)
		run(2 * sec)
		shot("menu_quit")
		t.Logf("after %02X: mode %d", k, mode())
	}
	run(5 * sec)
	shot("menu_back")
	if m := mode(); m != ModeMenu {
		t.Fatalf("after quitting the table: mode %d, want the menu", m)
	}
	// quitting saved the high scores in Saves, not in the game folder
	if st, err := os.Stat(filepath.Join(progs.Saves, "HISCORES.PD1")); err != nil || st.Size() == 0 {
		t.Fatalf("high scores not saved: %v", err)
	}
}

// TestOptionsScreen opens the menu's options (F10), switches to the high
// resolution, defines the keys A S D F and saves: the file goes to Saves
// and the table started next uses it.
func TestOptionsScreen(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:    dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2:   dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
		Menu:  dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment},
		Saves: t.TempDir(),
	}
	const epoch = 123456789 * int64(1e9)
	e, err := LoadMenu(progs, dir, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := epoch
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			if e.clip {
				e.Click()
			}
			e.Advance(now, nil)
		}
	}
	// x, y in pixels of the 320x200 options screen
	click := func(x, y int) {
		e.MouseMove(-2000, -2000)
		e.MouseMove(x*2, y)
		run(sec / 2)
		e.Click()
		run(sec)
	}
	run(5 * sec)
	e.Key(0x44) // F10
	run(3 * sec)
	click(290, 160) // resolution: high
	click(290, 132) // define the keys
	for _, k := range []uint8{0x1E, 0x1F, 0x20, 0x21} {
		e.Key(k)
		run(sec)
	}
	run(2 * sec)
	click(135, 183) // OK
	run(3 * sec)
	b, err := os.ReadFile(filepath.Join(progs.Saves, "DDPCOPTN.BIN"))
	if err != nil || len(b) != 13 {
		t.Fatalf("options not saved: %v % x", err, b)
	}
	t.Logf("DDPCOPTN.BIN % x", b)
	if b[4] != 0x03 || b[5] != 0x40 || b[12] != 2 {
		t.Fatalf("options % x: want the left flipper on A (03 40) and the high resolution (2)", b)
	}
	if m := func() uint32 { _, m, _, _ := e.State(); return m }(); m != ModeMenu {
		t.Fatalf("mode %d after OK, want the menu", m)
	}
	e.Key(0x3B) // F1: Ignition
	run(10 * sec)
	if got := e.m.C.RW(e.m.DataSeg, pd.Vars["key_left_flipper"]); got != 0x4003 {
		t.Fatalf("table's left flipper key %04X, want A (4003)", got)
	}
	if h := e.Frame().Bounds().Dy(); h != 350 {
		t.Fatalf("frame height %d, want 350 for the high resolution", h)
	}
}

// TestHistoryScreens goes through F9: the language flags, the history
// browser, its table list (mode 12h) and a table's page (VESA 101h).
func TestHistoryScreens(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:    dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2:   dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
		Menu:  dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment},
		Saves: t.TempDir(),
	}
	const epoch = 123456789 * int64(1e9)
	e, err := LoadMenu(progs, dir, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := epoch
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			if e.clip {
				e.Click()
			}
			e.Advance(now, nil)
		}
	}
	run(5 * sec)
	e.Key(0x43) // F9: the flags
	run(3 * sec)
	e.Click() // the pointer starts on the British flag
	run(4 * sec)
	e.MouseMove(-2000, -2000)
	e.MouseMove(150, 65) // Name
	run(sec / 2)
	e.Click()
	run(2 * sec)
	v := e.m.VGA
	if !v.Mode12 || e.Frame().Bounds().Dx() != 640 || e.Frame().Bounds().Dy() != 480 {
		t.Fatalf("table list: mode 12h %v, frame %v", v.Mode12, e.Frame().Bounds())
	}
	// the driver's range is the 640x480 screen's: the pointer reaches the
	// end of the list
	e.MouseMove(0, 2000)
	run(sec / 4)
	if y := e.m.Mouse.Y; y < 440 {
		t.Fatalf("pointer stops at y %d in the list", y)
	}
	e.MouseMove(0, 65-e.m.Mouse.Y)
	run(sec / 4)
	e.Click() // the table under the pointer
	run(3 * sec)
	lit := 0
	for _, b := range v.Linear {
		if b != 0 {
			lit++
		}
	}
	if !v.SVGA || lit < 100000 {
		t.Fatalf("table page: VESA %v, %d pixels drawn", v.SVGA, lit)
	}
}

// The intro (DDPCINTR) shows its pictures frame by frame with the CD's
// track playing (when the game has GOG's MUSIC folder); a click ends it.
func TestIntro(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:    dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2:   dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
		Menu:  dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment},
		Intro: dos.Program{New: func(c *x86.CPU) { intro.New(c) }, Names: intro.Names, Vars: intro.Vars, DataSeg: intro.DataSegment},
	}
	progs.Saves = t.TempDir()
	const epoch = 123456789 * int64(1e9)
	e, err := LoadMenu(progs, dir, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := epoch
	loud := 0
	run := func(d int64) {
		for until := now + d; now < until; now += sec / 100 {
			e.Advance(now, func(b []byte) {
				for j := 0; j+1 < len(b); j += 2 {
					if v := int16(uint16(b[j]) | uint16(b[j+1])<<8); v > 2000 || v < -2000 {
						loud++
					}
				}
			})
		}
	}
	run(3 * sec)
	if e.m == e.menu {
		t.Fatal("the intro is over after 3 s")
	}
	if f := e.m.Frame; f < 150 {
		t.Fatalf("intro at frame %d after 3 s", f)
	}
	if _, err := os.Stat(filepath.Join(dir, "MUSIC")); err == nil && loud < 10000 {
		t.Fatalf("CD track silent (%d loud samples)", loud)
	}
	e.Click()
	run(sec / 2)
	if e.m != e.menu || !e.clip {
		t.Fatal("a click does not end the intro")
	}
}
