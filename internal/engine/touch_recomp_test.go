//go:build recomp

package engine

import (
	"strconv"
	"testing"

	"pinballdreams/build/gen/pd"
)

// A phone in portrait shows whole tables; the finger pulls the plunger.
func TestWholeTables(t *testing.T) {
	dir := gameDir(t)
	for table := range TableCount {
		e, err := Load(tablePrograms(), dir, table, 0)
		if err != nil {
			t.Fatal(err)
		}
		run := engineClock(e).run
		run(2 * sec)
		e.SetFullTable(true)
		if s := e.Frame().Rect.Size(); s.X != 320 || s.Y != 536 {
			t.Fatalf("table %d: frame %v", table, s)
		}
		e.Key(0x1C)
		run(sec)
		if !e.MousePlunger() {
			t.Fatalf("table %d: no ball in the lane", table)
		}
		e.PullPlunger(32)
		run(sec / 4)
		saveShot(t, e, "whole-"+strconv.Itoa(table))
		if pull := e.m.C.RW(e.m.DataSeg, e.m.Prog.Vars["plunger_pull"]); pull != 32 {
			t.Errorf("table %d: pull %d", table, pull)
		}
		e.Click()
		run(3 * sec)
		if s := e.m.DataByte("game_state") & 0x0F; s != 5 {
			t.Errorf("table %d: state %d after letting go", table, s)
		}
		saveShot(t, e, "whole-play-"+strconv.Itoa(table))
		e.SetFullTable(false)
		if h := e.Frame().Rect.Dy(); h != 200 && h != 350 {
			t.Errorf("table %d: scrolled frame %d high", table, h)
		}
		e.Destroy()
	}
}

// The touch plunger moves the sprite as far as the key does, and pushed
// back to the start it does not shoot.
func TestTouchPlunger(t *testing.T) {
	e, err := Load(tablePrograms(), gameDir(t), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	run := engineClock(e).run
	run(2 * sec)
	e.Key(0x1C)
	run(sec)
	sprite := func() uint32 {
		p := pd.Vars["plunger_sprite"]
		return uint32(e.m.C.RB(e.m.DataSeg, p+8))<<16 | uint32(e.m.C.RW(e.m.DataSeg, p+6))
	}
	rest := sprite()
	e.PullPlunger(32)
	run(sec / 4)
	if got := sprite() - rest; got != 32*0x1000 {
		t.Errorf("sprite moved %X", got)
	}
	e.PullPlunger(0)
	run(sec / 4)
	e.Click()
	run(sec)
	if sprite() != rest || !e.MousePlunger() {
		t.Error("a plunger pushed back left the ball or the sprite elsewhere")
	}
}

func TestTouchMenu(t *testing.T) {
	e := startMenu(t, menuPrograms(t), gameDir(t))
	clock := menuClock(e)
	mode := func() uint32 { _, m, _, _ := e.State(); return m }
	clock.run(12 * sec)
	if mode() != ModeMenu || !e.PointerMenu() {
		t.Fatalf("mode %d, want the menu", mode())
	}
	scroll := func() uint16 { return e.m.C.RW(e.m.DataSeg, e.m.Prog.Vars["scroll_pos"]) }
	top := scroll()
	e.Touch(touchDown, 160, 150)
	e.Touch(touchMove, 160, 100)
	clock.run(sec)
	low := scroll()
	e.Touch(touchUp, 160, 100)
	clock.run(sec / 2)
	if low <= top || scroll() > low+2*80 {
		t.Errorf("drag: scroll %d, then %d, then %d", top, low, scroll())
	}
	saveShot(t, e, "menu-dragged")
	e.Touch(touchDown, 160, 60)
	e.Touch(touchMove, 160, 110)
	clock.run(3 * sec)
	e.Touch(touchUp, 160, 110)
	saveShot(t, e, "menu-top")
	e.Touch(touchDown, 80, 60)
	e.Touch(touchUp, 81, 61)
	clock.run(8 * sec)
	if m := mode(); m != ModeAttract {
		t.Errorf("tap on the first table: mode %d", m)
	}
}

// The prompts a phone needs buttons for have modes of their own.
func TestQuestionMode(t *testing.T) {
	e, err := Load(tablePrograms(), gameDir(t), 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	run := engineClock(e).run
	mode := func() uint32 { _, m, _, _ := e.State(); return m }
	run(2 * sec)
	e.Key(keyEsc)
	run(sec / 2)
	if mode() != ModeQuestion {
		t.Fatalf("Esc: mode %d", mode())
	}
	e.Key(0x31) // N
	run(sec / 2)
	if mode() != ModeAttract {
		t.Fatalf("N: mode %d", mode())
	}
}

// A pad starts a table from the Deluxe menu and answers the quit question.
func TestPadMenu(t *testing.T) {
	e := startMenu(t, menuPrograms(t), gameDir(t))
	c := &Core{e: e}
	clock := menuClock(e)
	mode := func() uint32 { _, m, _, _ := e.State(); return m }
	tap := func(button int, hold int64) {
		c.Gamepad(0, button, 1)
		clock.run(hold)
		c.Gamepad(0, button, 0)
	}
	clock.run(12 * sec)
	tap(11, sec/4) // the pointer starts between two tables' pictures
	tap(0, sec/10)
	clock.run(8 * sec)
	if mode() != ModeAttract {
		t.Fatalf("A on a table: mode %d", mode())
	}
	tap(4, sec/10)
	clock.run(sec / 2)
	if mode() != ModeQuestion {
		t.Fatalf("Back: mode %d", mode())
	}
	tap(1, sec/10)
	clock.run(sec / 2)
	if mode() != ModeAttract {
		t.Fatalf("B on the question: mode %d", mode())
	}
	tap(4, sec/10)
	clock.run(sec / 2)
	tap(0, sec/10)
	clock.run(4 * sec)
	if mode() != ModeMenu {
		t.Fatalf("A on the question: mode %d", mode())
	}
}
