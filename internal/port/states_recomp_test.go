//go:build recomp && !pdnative

package port

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"testing"

	"pinballdreams/internal/dos"
)

// TestStatesForced plays a game twice on every table, once translated
// and once with the ports, and compares all hint variables each frame.
// At the lost balls it sets up what random play rarely reaches: a held
// bonus, a multiplier and counted steps (first ball), a locked ball put
// back in play (second), an extra ball (third). It stops when the last ball is lost.
func TestStatesForced(t *testing.T) {
	for _, p := range programs(t) {
		for table := 0; table < 4; table++ {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				var names []string
				for n := range p.prog.Vars {
					names = append(names, n)
				}
				sort.Strings(names)
				run := func(port bool) ([][]uint16, map[string]int) {
					m, err := dos.Load(p.exe, p.prog, table)
					if err != nil {
						t.Fatal(err)
					}
					calls := map[string]int{}
					if port {
						b, err := Install(m.C, p.prog)
						if err != nil {
							t.Fatal(err)
						}
						b.Count(p.prog.Names, calls)
					}
					play(m, int64(table))
					inner := m.OnFrame
					var last uint8
					lost := 0
					released := 0
					var frames [][]uint16
					// A random game can leave the ball resting where no flipper
					// reaches it (PD table 1 with the shipped options: top right,
					// from frame 2250). Like a player, nudge after 300 frames still.
					var px, py uint16
					still, nudging := 0, 0
					r := func(v string) uint16 { return m.C.RW(m.DataSeg, p.prog.Vars[v]) }
					m.OnFrame = func(m *dos.Machine) bool {
						inner(m)
						st := m.DataByte("game_state") & 0x0F
						x := m.C.RW(m.DataSeg, p.prog.Vars["ball_x"]+1) >> 2
						y := m.C.RW(m.DataSeg, p.prog.Vars["ball_y"]+1) >> 2
						if st == 5 && x == px && y == py {
							still++
						} else {
							still = 0
						}
						px, py = x, y
						if still == 300 {
							m.SetBinding("key_nudge", true)
							nudging, still = 4, 0
						} else if nudging > 0 {
							if nudging--; nudging == 0 {
								m.SetBinding("key_nudge", false)
							}
						}
						if st == 6 && last != 6 {
							lost++
							switch lost {
							case 1:
								m.C.WB(m.DataSeg, p.prog.Vars["bonus_held"], 0xFF)
								m.C.WB(m.DataSeg, p.prog.Vars["bonus_multiplier"], 3)
								m.C.WW(m.DataSeg, r("player_record")+0x10, 0x12)
							case 2:
								m.C.WB(m.DataSeg, p.prog.Vars["lock_changed"], 0xFF)
								m.C.WW(m.DataSeg, r("lock_holes")+4, 0xFFFF)
							case 3:
								m.C.WB(m.DataSeg, p.prog.Vars["extra_balls"], 1)
							}
						}
						if last == 6 && st == 5 {
							released++
						}
						last = st
						row := make([]uint16, len(names))
						for i, n := range names {
							row[i] = m.C.RW(m.DataSeg, p.prog.Vars[n])
						}
						frames = append(frames, row)
						// stop at the last ball: game over runs the high score entry,
						// which waits for keys outside the frame loop
						return lost < 5 && m.Frame < 40000
					}
					if _, err := m.Run(); err != nil {
						t.Fatal(err)
					}
					if lost < 5 {
						t.Errorf("only %d balls lost", lost)
					}
					if released == 0 {
						t.Errorf("the locked ball was not put back in play")
					}
					return frames, calls
				}
				a, _ := run(false)
				b, calls := run(true)
				if len(a) != len(b) {
					t.Errorf("frames %d translated, %d ported", len(a), len(b))
				}
				for f := 0; f < len(a) && f < len(b); f++ {
					var diff []string
					for i := range names {
						if a[f][i] != b[f][i] {
							diff = append(diff, fmt.Sprintf("%s %04X/%04X", names[i], a[f][i], b[f][i]))
						}
					}
					if diff != nil {
						if len(diff) > 8 {
							diff = diff[:8]
						}
						t.Fatalf("frame %d: %v", f+1, diff)
					}
				}
				for _, n := range []string{"state_ball_lost", "end_of_ball_bonus", "add_count_points", "state_serve_ball", "serve_panel_text"} {
					if _, ok := p.prog.Names[n]; ok && calls[n] == 0 {
						t.Errorf("%s never ran", n)
					}
				}
				t.Logf("%d frames, calls %v", len(a), calls)
			})
		}
	}
}

// At the first attract dispatch request a reload and at the second request a
// quit. Let the original dispatcher run both transitions and the DOS exit.
func TestLoadReloadQuit(t *testing.T) {
	for _, p := range programs(t) {
		for table := 0; table < 4; table++ {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				type result struct {
					states    []string
					snapshots []map[string]uint16
					scores    []byte
				}
				run := func(ported bool) result {
					m, err := dos.Load(p.exe, p.prog, table)
					if err != nil {
						t.Fatal(err)
					}
					m.Saves = t.TempDir()
					var closed []string
					m.OnSave = func(path string) { closed = append(closed, path) }
					if ported {
						if _, err := Install(m.C, p.prog); err != nil {
							t.Fatal(err)
						}
					}
					c := m.C
					if c.Ports == nil {
						c.Ports = map[uint16]func(){}
					}
					var out result
					for _, name := range []string{"state_load_table", "state_reload", "state_quit"} {
						a := p.prog.Names[name]
						f := c.Ports[a]
						if ported && f == nil {
							t.Fatalf("missing port for %s", name)
						}
						if !ported {
							f = c.Orig[a]
						}
						c.Ports[a] = func() {
							f()
							out.states = append(out.states, name)
							vars := map[string]uint16{}
							for n, off := range p.prog.Vars {
								// The port skips SOUND.CFG on each load. The retired
								// DOS handle is different, so check the closed file below.
								if name == "state_quit" && n == "file_handle" {
									continue
								}
								vars[n] = c.RW(m.DataSeg, off)
							}
							out.snapshots = append(out.snapshots, vars)
						}
					}
					visits := 0
					c.Ports[p.prog.Names["state_attract"]] = func() {
						visits++
						next := uint16(0)
						if visits == 1 {
							next = 11
						}
						if visits > 2 {
							t.Fatal("unexpected attract visit")
						}
						c.WW(m.DataSeg, p.prog.Vars["game_state"], next)
						c.Ret = c.Pop()
					}
					why, err := m.Run()
					if err != nil || why != "exit 0" {
						t.Fatalf("exit: %s (%v)", why, err)
					}
					if !slices.Equal(out.states, []string{"state_load_table", "state_reload", "state_load_table", "state_quit"}) {
						t.Fatalf("state calls %v", out.states)
					}
					scores := "HISCORES.PD1"
					if p.label == "PD2" {
						scores = "HISCORES.PD2"
					}
					path := filepath.Join(m.Saves, scores)
					if !slices.Equal(closed, []string{path}) {
						t.Fatalf("closed saves %q, want only %q", closed, path)
					}
					out.scores, err = os.ReadFile(path)
					if err != nil || len(out.scores) != 4*4*9 {
						t.Fatalf("save %s: %d bytes, %v", scores, len(out.scores), err)
					}
					return out
				}
				want, got := run(false), run(true)
				for i, vars := range want.snapshots {
					for n, v := range vars {
						if w := got.snapshots[i][n]; v != w {
							t.Errorf("%s (%d), %s: translated %04X, ported %04X", want.states[i], i, n, v, w)
						}
					}
				}
				if !bytes.Equal(want.scores, got.scores) {
					t.Error("saved high scores differ")
				}
			})
		}
	}
}
