//go:build recomp

package engine

import "testing"

// loadCore starts table 0 behind the host interface.
func loadCore(t *testing.T) (*Core, *testClock) {
	t.Helper()
	dir := gameDir(t)
	e, err := Load(tablePrograms(), dir, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	c := newCore(e, dir, "", 0)
	t.Cleanup(func() { c.Close() })
	return c, &testClock{step: func(now int64) { c.Advance(now, func([]byte) error { return nil }) }}
}

func anyKeyDown(e *Engine) bool {
	a := int(e.m.DataSeg)*16 + int(e.m.Prog.Vars["key_state"])
	for _, b := range e.m.C.Mem[a : a+32] {
		if b != 0 {
			return true
		}
	}
	return false
}

// A host without the focus does not hear of releases, so losing it lets go
// of the keys; the high score entry would wait for them for ever.
func TestSuspendReleasesKeys(t *testing.T) {
	c, clock := loadCore(t)
	clock.run(2 * sec)
	c.Key(keyEnter)
	clock.run(sec)
	c.SetAction(uint32(Left), true)
	c.SetAction(uint32(Tilt), true)
	clock.run(sec / 10)
	c.SetAction(uint32(Spring), true)
	clock.run(sec / 5)
	if !anyKeyDown(c.e) || c.e.m.C.RW(c.e.m.DataSeg, c.e.m.Prog.Vars["plunger_pull"]) == 0 {
		t.Fatal("the keys did not go down")
	}
	c.Suspend()
	clock.now += 5 * sec
	c.Resume(clock.now)
	clock.run(sec)
	if anyKeyDown(c.e) {
		t.Error("a key is still down after the focus came back")
	}
	if !c.e.MousePlunger() {
		t.Error("losing the focus shot the ball")
	}
	c.SetAction(uint32(Spring), true)
	clock.run(sec)
	c.SetAction(uint32(Spring), false)
	clock.run(sec)
	if c.e.MousePlunger() {
		t.Error("the plunger does not work afterwards")
	}
}

func TestPadGone(t *testing.T) {
	c, clock := loadCore(t)
	clock.run(2 * sec)
	c.Gamepad(0, 9, 1)
	c.Gamepad(1, 5, 32767)
	clock.run(sec / 10)
	if !anyKeyDown(c.e) {
		t.Fatal("the pad's flippers did not go down")
	}
	c.Gamepad(3, 0, 0)
	clock.run(sec / 10)
	if anyKeyDown(c.e) {
		t.Error("a flipper stays up after the pad is gone")
	}
}

// A cancelled touch sends target 0 and no Click, then the pad or the
// keyboard has to be able to shoot.
func TestCancelledPull(t *testing.T) {
	c, clock := loadCore(t)
	clock.run(2 * sec)
	c.Key(keyEnter)
	clock.run(sec)
	c.PlungerTarget(20)
	clock.run(sec / 5)
	c.PlungerTarget(0)
	clock.run(sec / 2)
	if !c.e.MousePlunger() {
		t.Fatal("a cancelled touch shot the ball")
	}
	c.Gamepad(0, 0, 1)
	clock.run(sec)
	c.Gamepad(0, 0, 0)
	clock.run(sec)
	if c.e.MousePlunger() {
		t.Error("the pad's plunger does nothing after a cancelled touch")
	}
}

// A flipper held in the menu goes up while the table runs.
func TestMenuKeyAcrossTable(t *testing.T) {
	e := startMenu(t, menuPrograms(t), gameDir(t))
	clock := menuClock(e)
	clock.run(12 * sec)
	menu := e.menu
	until := func(what string, done func() bool) {
		t.Helper()
		for range 60 {
			if done() {
				return
			}
			clock.run(sec / 2)
		}
		t.Fatal(what)
	}
	e.Touch(touchDown, 80, 60)
	e.Touch(touchUp, 80, 60)
	clock.run(sec)
	e.SetAction(Right, true)
	until("no table", func() bool { return e.m != menu })
	clock.run(2 * sec)
	e.SetAction(Right, false)
	e.Key(keyEsc)
	clock.run(sec)
	e.Key(keyY)
	until("the table did not quit", func() bool { return e.m == menu })
	clock.run(sec)
	if anyKeyDown(e) {
		t.Error("the key is still down in the menu")
	}
}
