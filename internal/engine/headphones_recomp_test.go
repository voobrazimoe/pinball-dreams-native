//go:build recomp

package engine

import (
	"encoding/binary"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
)

// The saved setting changes a table's sound, but not what both sides have
// in common.
func TestHeadphonesAtTable(t *testing.T) {
	t.Setenv("PD_MENU", "off")
	dir := gameDir(t)
	play := func(value string) (pcm []byte) {
		state := t.TempDir()
		if err := settings.SetText(state, [2]string{"headphones", value}); err != nil {
			t.Fatal(err)
		}
		c, err := LoadCore(tablePrograms(), dir, state, epoch)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		(&testClock{now: epoch, step: func(now int64) {
			c.Advance(now, func(b []byte) error { pcm = append(pcm, b...); return nil })
		}}).run(6 * sec)
		return pcm
	}
	plain, soft := play("off"), play("on")
	if len(plain) != len(soft) {
		t.Fatalf("%d bytes became %d", len(plain), len(soft))
	}
	changed := 0
	for i := 0; i < len(plain); i += 4 {
		at := func(b []byte, i int) int { return int(int16(binary.LittleEndian.Uint16(b[i:]))) }
		l, r, sl, sr := at(plain, i), at(plain, i+2), at(soft, i), at(soft, i+2)
		if l != sl {
			changed++
		}
		if d := l + r - sl - sr; d < -1 || d > 1 {
			t.Fatalf("frame %d: %d %d became %d %d", i/4, l, r, sl, sr)
		}
	}
	if changed < len(plain)/4/10 {
		t.Fatalf("only %d frames of %d changed", changed, len(plain)/4)
	}
}

// H switches it during a game only, and keeps it.
func TestHeadphonesKey(t *testing.T) {
	t.Setenv("PD_MENU", "off")
	state := t.TempDir()
	c, err := LoadCore(tablePrograms(), gameDir(t), state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	clock := &testClock{now: epoch, step: func(now int64) { c.Advance(now, func([]byte) error { return nil }) }}
	clock.run(5 * sec)
	if c.Key(keyH); c.headphones.On {
		t.Fatalf("H works in mode %d", c.State().Mode)
	}
	c.Key(0x3b) // F1
	clock.run(5 * sec)
	if c.State().Mode != ModePlaying {
		t.Fatalf("mode %d, not playing", c.State().Mode)
	}
	c.Key(keyH)
	if text, _ := settings.ReadText(state); !c.headphones.On || text["headphones"] != "on" {
		t.Fatalf("H: %v, saved %q", c.headphones.On, text["headphones"])
	}
	if c.Key(keyH); c.headphones.On {
		t.Fatal("H does not switch back")
	}
}

// The Deluxe options have a button for it, by mouse and by keyboard.
func TestHeadphonesInDeluxeOptions(t *testing.T) {
	progs := menuPrograms(t)
	c, err := LoadCore(progs, gameDir(t), progs.Saves, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	clock := menuClock(c.e)
	tap := func(code uint8) { c.e.Key(code); clock.run(sec / 2) }
	check := func(on bool, saved, when string) {
		t.Helper()
		text, _ := settings.ReadText(progs.Saves)
		if c.headphones.On != on || text["headphones"] != saved {
			t.Fatalf("%s: %v, saved %q", when, c.headphones.On, text["headphones"])
		}
	}
	open := func() {
		clock.run(3 * sec)
		tap(0x44)
		clock.run(3 * sec)
	}
	clock.run(2 * sec)
	open()
	clickOption(c.e, clock, 240, 185)
	check(true, "", "a click")
	saveShot(t, c.e, "deluxe-headphones")
	clickOption(c.e, clock, 188, 185) // Cancel
	check(false, "", "Cancel")
	open()
	tap(0x48) // up to Save and exit,
	tap(0x48) // and to the button above it
	tap(0x1c)
	tap(1)
	check(true, "on", "Escape")
}
