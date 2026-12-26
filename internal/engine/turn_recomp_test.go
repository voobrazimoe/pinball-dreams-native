//go:build recomp

package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"

	"pinballdreams/internal/install"
)

// A picture turned at a table shows the whole of it, and the earlier view
// comes back without the turn.
func TestTurnAtTable(t *testing.T) {
	t.Setenv("PD_MENU", "off")
	dir, state := gameDir(t), t.TempDir()
	open := func() *Core {
		c, err := LoadCore(tablePrograms(), dir, state, epoch)
		if err != nil {
			t.Fatal(err)
		}
		(&testClock{now: epoch, step: func(now int64) { c.Advance(now, func([]byte) error { return nil }) }}).run(2 * sec)
		return c
	}
	check := func(c *Core, turn hostabi.Turn, whole bool, when string) {
		t.Helper()
		if c.Turn() != turn || (c.Frame().Rect.Dy() == 536) != whole {
			t.Errorf("%s: turn %v, frame %d high", when, c.Turn(), c.Frame().Rect.Dy())
		}
	}
	c := open()
	check(c, hostabi.TurnNone, false, "at start")
	c.SetTurnSupport(true)
	c.SetTurn(hostabi.TurnRight)
	check(c, hostabi.TurnRight, true, "right")
	c.SetTurn(hostabi.TurnLeft)
	check(c, hostabi.TurnLeft, true, "left")
	c.SetTurn(hostabi.TurnNone)
	check(c, hostabi.TurnNone, false, "off")
	c.SetTurn(hostabi.TurnLeft)
	c.Close()

	c = open()
	defer c.Close()
	check(c, hostabi.TurnNone, true, "a host that can't turn")
	c.SetTurnSupport(true)
	check(c, hostabi.TurnLeft, true, "the next launch")
}

// The Deluxe options have a button for it, by keyboard and by mouse.
func TestTurnInDeluxeOptions(t *testing.T) {
	progs := menuPrograms(t)
	c, err := LoadCore(progs, gameDir(t), progs.Saves, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetTurnSupport(true)
	clock := menuClock(c.e)
	tap := func(code uint8) { c.e.Key(code); clock.run(sec / 2) }
	open := func() {
		clock.run(3 * sec)
		tap(0x44)
		clock.run(3 * sec)
	}
	saved := func() string {
		text, _ := settings.ReadText(progs.Saves)
		return text["rotate"]
	}
	clock.run(2 * sec)
	open()
	clickOption(c.e, clock, 290, 185)
	if c.Turn() != hostabi.TurnRight || saved() != "" {
		t.Fatalf("a click: turn %v, saved %q", c.Turn(), saved())
	}
	saveShot(t, c.e, "deluxe-turn")
	clickOption(c.e, clock, 188, 185) // Cancel
	if c.Turn() != hostabi.TurnNone || saved() != "" {
		t.Fatalf("Cancel: turn %v, saved %q", c.Turn(), saved())
	}
	open()
	for range 6 {
		tap(0x50)
	}
	tap(0x1c)
	tap(0x1c)
	tap(1)
	if c.Turn() != hostabi.TurnLeft || saved() != "left" || !c.wholeTable {
		t.Fatalf("Escape: turn %v, saved %q, whole table %v", c.Turn(), saved(), c.wholeTable)
	}
}

// The DOS editions' options have a row for it.
func TestTurnInDOSOptions(t *testing.T) {
	source := os.Getenv("PD_DOS1_DIR")
	if source == "" {
		t.Skip("PD_DOS1_DIR is not set")
	}
	data, state := filepath.Join(t.TempDir(), "Data"), t.TempDir()
	if err := install.ImportNew(source, data); err != nil {
		t.Fatal(err)
	}
	c, err := LoadCore(tablePrograms(), data, state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetCRTSupport(true)
	c.SetTurnSupport(true)
	clock := menuClock(c.e)
	tap := func(code uint8) { c.Key(code); clock.run(sec / 4) }
	clock.run(sec / 2)
	tap(0x44)
	for range dosTurnRow {
		tap(0x0f)
	}
	tap(0x1c)
	saveShot(t, c.e, "dos-turn")
	if c.Turn() != hostabi.TurnRight {
		t.Fatalf("turn %v", c.Turn())
	}
	tap(1)
	if text, _ := settings.ReadText(c.state); text["rotate"] != "right" {
		t.Fatalf("saved %q", text["rotate"])
	}
}
