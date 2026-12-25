//go:build recomp && pdnative

package engine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pinballdreams/internal/install"
)

func coreClock(c *Core) *testClock {
	return &testClock{now: epoch, step: func(now int64) { c.Advance(now, func([]byte) error { return nil }) }}
}

func openCore(t *testing.T, p Programs, data, state string) (*Core, *testClock) {
	t.Helper()
	c, err := LoadCore(p, data, state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	return c, coreClock(c)
}

func wantMode(t *testing.T, c *Core, want uint32, when string) {
	t.Helper()
	if s := c.State(); s.Mode != want {
		t.Fatalf("%s: mode %d (game state %d), want %d", when, s.Mode, c.e.m.DataByte("game_state"), want)
	}
}

func memory(c *Core, name string, n int) []byte {
	a := int(c.e.m.DataSeg)*16 + int(c.e.m.Prog.Vars[name])
	return bytes.Clone(c.e.m.C.Mem[a : a+n])
}

func launchBall(t *testing.T, c *Core, clock *testClock) {
	t.Helper()
	c.SetAction(uint32(Spring), true)
	clock.run(sec)
	c.SetAction(uint32(Spring), false)
	for i := 0; i < 100 && c.e.m.DataByte("game_state") != statePlay; i++ {
		clock.run(sec / 20)
	}
	if s := c.e.m.DataByte("game_state"); s != statePlay {
		t.Fatalf("no launch, state %d", s)
	}
}

// The system ends the app in the background: the next launch shows the
// paused game, with the score, the ball and the picture it had.
func checkSuspendedGame(t *testing.T, p Programs, data, state, folder string, table int, start func(*Core, *testClock)) {
	t.Helper()
	file := suspendedPath(folder)
	exists := func() bool { _, err := os.Stat(file); return err == nil }
	c, clock := openCore(t, p, data, state)
	start(c, clock)
	wantMode(t, c, ModeAttract, "table")
	c.Suspend()
	if exists() {
		t.Error("the attract mode left a suspended game")
	}
	c.Resume(clock.now)
	c.Key(keyF1)
	c.Key(keyF1 + 1) // two players
	clock.run(3 * sec)

	// in the lane
	c.Suspend()
	if !exists() {
		t.Fatal("no suspended game in the lane")
	}
	c.Close()
	c, clock = openCore(t, p, data, state)
	if exists() {
		t.Error("the file outlived the launch")
	}
	clock.run(sec)
	if c.e.Table() != table || !c.e.MousePlunger() {
		t.Fatalf("after the lane: table %d, state %d", c.e.Table(), c.e.m.DataByte("game_state"))
	}
	launchBall(t, c, clock)
	clock.run(sec / 2)

	// in play
	c.Suspend()
	wantMode(t, c, ModePaused, "focus lost in play")
	vars := []string{"ball_x", "ball_y", "ball_dx", "ball_dy", "player_records_data", "last_player", "game_state"}
	at := map[string][]byte{}
	for _, v := range vars {
		if _, ok := c.e.m.Prog.Vars[v]; !ok {
			t.Fatalf("no variable %s", v)
		}
		at[v] = memory(c, v, 2)
	}
	frame := bytes.Clone(c.Frame().Pix)
	c.Close()
	c, clock = openCore(t, p, data, state)
	defer func() { c.Close() }()
	clock.run(sec)
	wantMode(t, c, ModePaused, "the next launch")
	for _, v := range vars {
		if got := memory(c, v, 2); !bytes.Equal(got, at[v]) {
			t.Errorf("%s is %x, was %x", v, got, at[v])
		}
	}
	if !bytes.Equal(frame, c.Frame().Pix) {
		t.Error("the picture changed")
	}
	c.SetAction(uint32(Right), true)
	clock.run(sec / 10)
	c.SetAction(uint32(Right), false)
	clock.run(sec / 4)
	if bytes.Equal(memory(c, "ball_y", 2), at["ball_y"]) {
		t.Error("the ball stands still after the pause")
	}

	// coming back in the same process, and quitting, leave no game
	c.Suspend()
	c.Resume(clock.now)
	if exists() {
		t.Error("the file outlived coming back")
	}
	clock.run(sec / 10)
	c.Key(keyEnter)
	clock.run(sec / 5)
	c.Key(keyEsc) // to the attract mode
	clock.run(2 * sec)
	c.Key(keyEsc)
	clock.run(sec)
	c.Key(keyY)
	if c.e.menu != nil {
		for i := 0; i < 40 && !c.e.InMenu(); i++ {
			clock.run(sec / 2)
		}
		clock.run(3 * sec)
		if !c.e.InMenu() {
			t.Fatalf("no menu after quitting, mode %d", c.State().Mode)
		}
		saveShot(t, c.e, fmt.Sprintf("menu_after_suspended%d", table))
	}
}

func TestSuspendedGame(t *testing.T) {
	dir := gameDir(t)
	for table := range TableCount {
		t.Run(fmt.Sprint(table), func(t *testing.T) {
			t.Setenv("PD_MENU", "")
			state := t.TempDir()
			checkSuspendedGame(t, menuPrograms(t), dir, state, state, table, func(c *Core, clock *testClock) {
				for i := 0; i < 300 && (!c.e.InMenu() || c.e.clip); i++ {
					clock.run(sec / 10)
					c.Key(keySpace)
				}
				clock.run(8 * sec)
				c.Key(keyF1 + uint8(table))
				for i := 0; i < 60 && c.State().Mode != ModeAttract; i++ {
					clock.run(sec / 2)
				}
			})
		})
	}
}

func TestSuspendedGameDOS(t *testing.T) {
	for id := 1; id <= 2; id++ {
		t.Run(fmt.Sprint(id), func(t *testing.T) {
			source := os.Getenv(fmt.Sprintf("PD_DOS%d_DIR", id))
			if source == "" {
				t.Skip("no DOS edition")
			}
			t.Setenv("PD_MENU", "")
			data, state := filepath.Join(t.TempDir(), "Data"), t.TempDir()
			if err := install.ImportNew(source, data); err != nil {
				t.Fatal(err)
			}
			p := tablePrograms()
			p.Intro = true
			checkSuspendedGame(t, p, data, state, filepath.Join(state, fmt.Sprintf("DOS%d", id)), 4*(id-1)+2, func(c *Core, clock *testClock) {
				clock.run(sec)
				for i := 0; i < 100 && !c.e.InMenu(); i++ {
					c.Key(keySpace)
					clock.run(sec / 4)
				}
				clock.run(sec)
				c.Key(keyF1 + 2)
				for i := 0; i < 60 && c.State().Mode != ModeAttract; i++ {
					clock.run(sec / 2)
				}
			})
		})
	}
}

// A file that does not fit is dropped and the app starts as usual.
func TestSuspendedGameRefused(t *testing.T) {
	dir := gameDir(t)
	t.Setenv("PD_MENU", "off")
	p, state := tablePrograms(), t.TempDir()
	c, clock := openCore(t, p, dir, state)
	clock.run(2 * sec)
	c.Key(keyEnter)
	clock.run(sec)
	c.Suspend()
	good, err := os.ReadFile(suspendedPath(state))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d bytes", len(good))
	game := *c.e.last
	c.Close()
	other := game
	other.Base[0]++
	short := game
	m := *game.Machine
	m.Mem = m.Mem[:100]
	short.Machine = &m
	for name, write := range map[string]func(){
		"cut":        func() { os.WriteFile(suspendedPath(state), good[:len(good)/2], 0o600) },
		"no gzip":    func() { os.WriteFile(suspendedPath(state), []byte("x"), 0o600) },
		"other data": func() { saveSuspended(state, &other) },
		"short":      func() { saveSuspended(state, &short) },
	} {
		write()
		c, clock := openCore(t, p, dir, state)
		clock.run(2 * sec)
		wantMode(t, c, ModeAttract, name)
		if _, err := os.Stat(suspendedPath(state)); err == nil {
			t.Errorf("%s: the file stays", name)
		}
		c.Close()
	}
}

// The scores are written when they are entered, not when the table quits,
// and a finished entry is not a game to go on with.
func TestScoresSavedAtOnce(t *testing.T) {
	dir := gameDir(t)
	t.Setenv("PD_MENU", "off")
	state := t.TempDir()
	c, clock := openCore(t, tablePrograms(), dir, state)
	defer func() { c.Close() }()
	clock.run(2 * sec)
	c.Key(keyEnter)
	clock.run(sec)
	launchBall(t, c, clock)
	m := c.e.m
	record := m.C.RW(m.DataSeg, m.Prog.Vars["player_record"])
	for i := range uint16(6) {
		m.C.WB(m.DataSeg, record+i, 0x55)
	}
	m.C.WW(m.DataSeg, m.Prog.Vars["game_state"], stateGameOver)
	for i := 0; i < 50 && c.State().Mode != ModeInitials; i++ {
		clock.run(sec / 5)
	}
	wantMode(t, c, ModeInitials, "game over")
	c.Suspend()
	c.Close()
	c, clock = openCore(t, tablePrograms(), dir, state)
	for i := 0; i < 50 && c.State().Mode != ModeInitials; i++ {
		clock.run(sec / 5)
	}
	wantMode(t, c, ModeInitials, "the next launch")
	for _, k := range []uint8{0x32, 0x12, 0x1F} { // MES
		c.Key(k)
		clock.run(sec)
	}
	for i := 0; i < 50 && !c.e.host.Scored; i++ {
		clock.run(sec / 5)
	}
	b, err := os.ReadFile(filepath.Join(state, "HISCORES.PD1"))
	if err != nil || !bytes.Contains(b, []byte("MES")) {
		t.Fatalf("the score is not saved: %v %q", err, b)
	}
	c.Suspend()
	if _, err := os.Stat(suspendedPath(state)); err == nil {
		t.Error("a finished score entry was kept as a game")
	}
}
