//go:build recomp

package engine

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pinballdreams/build/gen/menu"
	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

const (
	sec = int64(1e9)
	// A host clock far from zero, like mach_absolute_time.
	epoch = 123456789 * sec
)

func gameDir(t *testing.T) string {
	t.Helper()
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	return dir
}

func tablePrograms() Programs {
	return Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
}

func menuPrograms(t *testing.T) Programs {
	p := tablePrograms()
	p.Menu = dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment}
	p.Saves = t.TempDir()
	return p
}

func startMenu(t *testing.T, p Programs, dir string) *Engine {
	t.Helper()
	e, err := LoadMenu(p, dir, epoch)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Destroy)
	return e
}

type testClock struct {
	now  int64
	step func(int64)
}

func (c *testClock) run(ns int64) {
	for until := c.now + ns; c.now < until; c.now += sec / 100 {
		c.step(c.now)
	}
}

func engineClock(e *Engine) *testClock {
	return &testClock{step: func(now int64) { e.Advance(now, nil) }}
}

func menuClock(e *Engine) *testClock {
	return &testClock{now: epoch, step: func(now int64) {
		if e.clip {
			e.Click()
		}
		e.Advance(now, nil)
	}}
}

// Options uses 320x200 pixels and two horizontal mouse units per pixel.
func clickOption(e *Engine, clock *testClock, x, y int) {
	e.MouseMove(-2000, -2000)
	e.MouseMove(x*2, y)
	clock.run(sec / 2)
	e.Click()
	clock.run(sec)
}

func saveShot(t *testing.T, e *Engine, name string) {
	t.Helper()
	if os.Getenv("PD_SHOTS") == "" {
		return
	}
	f, err := os.Create(filepath.Join("..", "..", "build", name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	err = png.Encode(f, e.Frame())
	closeErr := f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if closeErr != nil {
		t.Fatal(closeErr)
	}
}

// gameWithOptions links the game files into a new folder and writes
// DDPCOPTN.BIN there, or leaves it out when opts is nil.
func gameWithOptions(t *testing.T, dir string, opts []byte) string {
	t.Helper()
	dir, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var originalDeluxe string
	for _, e := range entries {
		if strings.EqualFold(e.Name(), "DELUXE") {
			originalDeluxe = filepath.Join(dir, e.Name())
		} else {
			if err := os.Symlink(filepath.Join(dir, e.Name()), filepath.Join(out, e.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	deluxe := filepath.Join(out, "DELUXE")
	if err := os.Mkdir(deluxe, 0o755); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(originalDeluxe)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if !strings.EqualFold(f.Name(), "DDPCOPTN.BIN") {
			if err := os.Symlink(filepath.Join(originalDeluxe, f.Name()), filepath.Join(deluxe, f.Name())); err != nil {
				t.Fatal(err)
			}
		}
	}
	if opts != nil {
		if err := os.WriteFile(filepath.Join(deluxe, "DDPCOPTN.BIN"), opts, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return out
}
