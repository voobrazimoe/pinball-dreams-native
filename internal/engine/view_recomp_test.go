//go:build recomp

package engine

import "testing"

// V switches the view at a table, is kept, and stays a letter in a name.
func TestVSwitchesView(t *testing.T) {
	t.Setenv("PD_MENU", "off")
	dir, state := gameDir(t), t.TempDir()
	open := func() (*Core, *testClock) {
		c, err := LoadCore(tablePrograms(), dir, state, epoch)
		if err != nil {
			t.Fatal(err)
		}
		return c, &testClock{now: epoch, step: func(now int64) { c.Advance(now, func([]byte) error { return nil }) }}
	}
	whole := func(c *Core, want bool, when string) {
		t.Helper()
		if h := c.Frame().Rect.Dy(); (h == 536) != want {
			t.Errorf("%s: frame %d high", when, h)
		}
	}
	c, clock := open()
	clock.run(2 * sec)
	whole(c, false, "at start")
	c.Key(keyV)
	whole(c, true, "V")
	c.SetPresentation(true)
	c.SetPresentation(false)
	clock.run(sec)
	whole(c, true, "after an upright screen")
	c.Close()

	c, clock = open()
	defer func() { c.Close() }()
	clock.run(2 * sec)
	whole(c, true, "the next launch")
	c.Key(keyV)
	whole(c, false, "V again")
	c.SetPresentation(true)
	c.Key(keyV)
	c.Key(keyV)
	whole(c, true, "an upright screen")
	c.SetPresentation(false)
	whole(c, false, "on its side again")
	c.e.host.Initials = true
	c.Key(keyV)
	whole(c, false, "V in a name")
	c.e.host.Initials = false
}

// The selector has one view: V does nothing there.
func TestVInMenu(t *testing.T) {
	e := startMenu(t, menuPrograms(t), gameDir(t))
	c := newCore(e, gameDir(t), "", epoch)
	clock := menuClock(e)
	clock.run(12 * sec)
	if !e.InMenu() {
		t.Fatal("no menu")
	}
	c.Key(keyV)
	if c.wholeTable {
		t.Error("V switched the view in the menu")
	}
}
