//go:build recomp

package physics

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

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
		{filepath.Join(dir, "DREAMS1", "PD.EXE"), dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars}, pd.DataSegment, "PD"},
		{filepath.Join(dir, "DREAMS2", "PD2.EXE"), dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars}, pd2.DataSegment, "PD2"},
	}
}

// play starts a game and keeps the ball moving: the plunger now and then,
// the flippers at random.
func play(m *dos.Machine, seed int64) {
	r := rand.New(rand.NewSource(seed))
	held := map[uint8]int{}
	press := func(code uint8, n int) {
		m.SetKey(code, true)
		held[code] = n
	}
	m.OnFrame = func(m *dos.Machine) bool {
		for code, n := range held {
			if n--; n <= 0 {
				m.SetKey(code, false)
				delete(held, code)
			} else {
				held[code] = n
			}
		}
		f := m.Frame
		switch {
		case f == 1500 || f == 1600:
			press(0x3B, 4) // F1: one player
		case f > 1700 && f%500 == 0:
			press(0xD0, 60+r.Intn(30)) // plunger
		case f > 1700 && r.Intn(25) == 0:
			press([]uint8{0x2A, 0x36}[r.Intn(2)], 4+r.Intn(10))
		}
		return true
	}
}

func frames() int {
	if testing.Short() {
		return 3000
	}
	return 12000
}

// TestPortsMatchTranslation runs every table with the ports checked call
// by call against the translated routines.
func TestPortsMatchTranslation(t *testing.T) {
	for _, p := range programs(t) {
		for table := 0; table < 4; table++ {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				m, err := dos.Load(p.exe, p.prog, table)
				if err != nil {
					t.Fatal(err)
				}
				b, err := Install(m.C, p.prog.Names, p.prog.Vars, p.dseg)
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
				play(m, int64(table))
				n := frames()
				inner := m.OnFrame
				m.OnFrame = func(m *dos.Machine) bool { inner(m); return m.Frame < n && bad < 10 }
				m.Run()
				t.Logf("calls %v", calls)
				for _, r := range Routines {
					if calls[r] == 0 {
						t.Errorf("%s never ran", r)
					}
				}
			})
		}
	}
}
