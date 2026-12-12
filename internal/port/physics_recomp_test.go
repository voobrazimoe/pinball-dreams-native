//go:build recomp && !pdnative

package port

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

type program struct {
	exe   string
	prog  dos.Program
	dseg  uint16
	label string
}

func programs(t *testing.T) []program {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	return []program{
		{filepath.Join(dir, "DREAMS1", "PD.EXE"), dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup}, pd.DataSegment, "PD"},
		{filepath.Join(dir, "DREAMS2", "PD2.EXE"), dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup}, pd2.DataSegment, "PD2"},
	}
}

// play starts a game and keeps the ball moving: the plunger now and then,
// the flippers at random.
// flipperKeys are the bindings play() holds. They follow the options file
// (the shipped DDPCOPTN.BIN puts the flippers on Ctrl), never fixed codes.
var flipperKeys = []string{"key_left_flipper", "key_right_flipper", "key_plunger"}

func play(m *dos.Machine, seed int64) {
	r := rand.New(rand.NewSource(seed))
	held := map[string]int{}
	f1 := 0
	press := func(binding string, n int) {
		m.SetBinding(binding, true)
		held[binding] = n
	}
	m.OnFrame = func(m *dos.Machine) bool {
		for binding, n := range held {
			if n--; n <= 0 {
				m.SetBinding(binding, false)
				delete(held, binding)
			} else {
				held[binding] = n
			}
		}
		if f1 > 0 {
			if f1--; f1 == 0 {
				m.SetKey(0x3B, false)
			}
		}
		f := m.Frame
		switch {
		case f == 1500 || f == 1600:
			m.SetKey(0x3B, true) // F1: one player
			f1 = 4
		case f > 1700 && f%500 == 0:
			press("key_plunger", 60+r.Intn(30))
		case f > 1700 && r.Intn(25) == 0:
			press(flipperKeys[r.Intn(2)], 4+r.Intn(10))
		}
		return true
	}
}

// games per table
func games() int {
	if testing.Short() {
		return 1
	}
	return 3
}

func frames() int {
	if n, err := strconv.Atoi(os.Getenv("PD_FRAMES")); err == nil {
		return n
	}
	if testing.Short() {
		return 3000
	}
	return 20000
}

// TestPortsMatchTranslation runs every table with the ports checked call
// by call against the translated routines.
func TestPortsMatchTranslation(t *testing.T) {
	for _, p := range programs(t) {
		for i := 0; i < 4*games(); i++ {
			table, seed := i%4, int64(i)
			t.Run(fmt.Sprintf("%s-%d-game%d", p.label, table, i/4), func(t *testing.T) {
				m, err := dos.Load(p.exe, p.prog, table)
				if err != nil {
					t.Fatal(err)
				}
				b, err := Install(m.C, p.prog)
				if err != nil {
					t.Fatal(err)
				}
				calls := map[string]int{}
				bad := 0
				b.Check(p.prog.Names, func(routine, what string) {
					if bad++; bad <= 10 {
						t.Errorf("frame %d %s: %s", m.Frame, routine, what)
					}
				})
				b.Count(p.prog.Names, calls)
				play(m, seed)
				n := frames()
				inner := m.OnFrame
				start := time.Now()
				var last uint8
				lost := 0
				m.OnFrame = func(m *dos.Machine) bool {
					inner(m)
					if m.Frame%1000 == 0 && os.Getenv("PD_PROGRESS") != "" {
						t.Logf("frame %d %v", m.Frame, time.Since(start))
					}
					// stop at the third lost ball: the high score entry
					// after the game waits for keys outside the frame loop
					st := m.DataByte("game_state") & 0x0F
					if st == 6 && last != 6 {
						lost++
					}
					last = st
					return m.Frame < n && bad < 10 && lost < 3
				}
				m.Run()
				t.Logf("calls %v, walk %v", calls, b.Paths)
				// the ports call each other directly: only the entry from
				// the translated ball_frame goes through the wrappers
				if calls["ball_frame"] == 0 || b.Paths["bounce"] == 0 {
					t.Errorf("the ball never moved or bounced")
				}
			})
		}
	}
}
