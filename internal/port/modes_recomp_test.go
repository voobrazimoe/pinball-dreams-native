//go:build recomp && !pdnative

package port

import (
	"fmt"
	"testing"

	"pinballdreams/internal/dos"
)

// forced are the mode routines that random play rarely reaches. The test
// calls them during a game with the check on, so each port is still
// compared with its translation on real game state.
var forced = []string{
	"mode_step_and_light", "award_extra_ball", "collect_lock_jackpot",
	"add_hold_pool", "double_score", "double_bonus", "hold_bonus",
	"show_progress_message", "collect_jackpot", "raise_jackpot",
	"check_hole_capture", "check_hole_capture_2", "check_hole_capture_3",
	"count_mode_progress", "add_record_score", "bcd_sub",
	"tally_bonus", // runs frames of its own: the frames inside only play
}

// TestModeRoutinesForced calls each mode routine once a frame in turn
// (and runs the roulette to its end) during a game on every table.
func TestModeRoutinesForced(t *testing.T) {
	for _, p := range programs(t) {
		for table := 0; table < 4; table++ {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				m, err := dos.Load(p.exe, p.prog, table)
				if err != nil {
					t.Fatal(err)
				}
				b, err := Install(m.C, p.prog)
				if err != nil {
					t.Fatal(err)
				}
				bad := 0
				b.Check(p.prog.Names, func(routine, what string) {
					if bad++; bad <= 10 {
						t.Errorf("frame %d %s: %s", m.Frame, routine, what)
					}
				})
				calls := map[string]int{}
				b.Count(p.prog.Names, calls)
				play(m, int64(table))
				inner := m.OnFrame
				c := m.C
				nested := false
				run := func(name string) {
					save := *c
					c.BP = b.rw(b.v.playerRecord)
					c.DI = b.rw(b.v.holdMode)
					if name == "bcd_sub" {
						c.DI, c.BP = c.BP, b.v.jackpotStep
					}
					nested = true
					b.callAt(p.prog.Names[name])
					nested = false
					zf := c.ZF
					*c = save
					c.ZF = zf
				}
				// the roulette first: the hole captures at the end of
				// the list take the ball out of play
				i, spinning := 0, -1
				var last uint8
				lost := 0
				m.OnFrame = func(m *dos.Machine) bool {
					inner(m)
					if nested {
						return true
					}
					// stop at the third lost ball, before the high score
					// entry that waits for keys outside the frame loop
					st := m.DataByte("game_state") & 0x0F
					if st == 6 && last != 6 {
						lost++
					}
					last = st
					if m.Frame > 2500 && (st == 4 || st == 5) {
						switch {
						case spinning != 0:
							run("spin_roulette")
							if spinning++; spinning > 1 && c.ZF || spinning > 2000 {
								spinning = 0
							}
						case m.Frame%7 == 0 && i < len(forced):
							run(forced[i])
							i++
						}
					}
					return m.Frame < 8000 && bad < 10 && lost < 3
				}
				m.Run()
				for _, n := range append(forced, "spin_roulette", "tally_step") {
					if calls[n] == 0 {
						t.Errorf("%s never ran", n)
					}
				}
				t.Logf("calls %v", calls)
			})
		}
	}
}
