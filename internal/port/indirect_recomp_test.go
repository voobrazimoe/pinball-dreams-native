//go:build recomp && !pdnative

package port

import (
	"fmt"
	"testing"

	"pinballdreams/internal/dos"
)

// These targets appear in table records but rarely run in recorded games.
// Run them on a separate machine after table setup so real lock lists and
// player records are available. Check compares with the translated bodies.
func TestIndirectHandlers(t *testing.T) {
	for _, p := range programs(t) {
		for table := range 4 {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				m, err := dos.Load(p.exe, p.prog, table)
				if err != nil {
					t.Fatal(err)
				}
				b, err := Install(m.C, p.prog)
				if err != nil {
					t.Fatal(err)
				}
				m.Saves = t.TempDir()
				m.OnFrame = func(m *dos.Machine) bool { return m.Frame < 100 }
				if why, err := m.Run(); err != nil || m.Frame != 100 {
					t.Fatalf("startup %s: %v", why, err)
				}
				v := &b.v
				check := func(a uint16) {
					if m.C.Ports[a] == nil {
						t.Fatalf("missing target %04x", a)
					}
				}
				for i := range uint16(16) {
					check(b.rw(v.stateTable + i*2))
				}
				for i := range uint16(8) {
					check(b.rw(v.hitHandlers + i*2))
				}
				for _, s := range p.prog.Setup {
					if s[1] == 2 {
						check(s[2])
					}
				}
				b.Check(p.prog.Names, func(name, what string) { t.Errorf("%s: %s", name, what) })
				b.wb(v.playerBit, 2)
				for _, changed := range []byte{0, 255} {
					b.wb(v.lockChanged, changed)
					b.call("arm_lock_lights")
				}
				b.call("switch_game_record")
				b.call("mode_routine_none_5")
				b.call("mode_routine_none_6")
				b.ww(v.playerRecord, v.playerRecordsData)
				for last := range byte(4) {
					b.wb(v.lastPlayer, last)
					for i := range uint16(4) {
						b.ww(v.playerRecordsData+0x98*i, 0x100+i)
					}
					b.call("add_matching_score")
				}
			})
		}
	}
}

// No normal transition to slot 12 is known. Force it once and check that
// the panel message, timing and transition back to reload are preserved.
func TestUnusedScoreState(t *testing.T) {
	for _, p := range programs(t) {
		t.Run(p.label, func(t *testing.T) {
			type result struct {
				digits [12]byte
				frames int
			}
			run := func(native bool) result {
				m, err := dos.Load(p.exe, p.prog, 0)
				if err != nil {
					t.Fatal(err)
				}
				c, v := m.C, p.prog.Vars
				if native {
					if _, err := Install(c, p.prog); err != nil {
						t.Fatal(err)
					}
					c.Funcs = c.Ports
				} else {
					c.Ports = map[uint16]func(){}
				}
				var got result
				m.Saves = t.TempDir()
				m.OnFrame = func(m *dos.Machine) bool { return m.Frame < 1500 }
				c.Ports[p.prog.Names["state_attract"]] = func() {
					for i := range uint16(6) {
						c.WB(m.DataSeg, v["player_records_data"]+i, 0x12+byte(i))
					}
					c.WW(m.DataSeg, v["game_state"], 12)
					c.Ret = c.Pop()
				}
				c.Ports[p.prog.Names["state_reload"]] = func() {
					dest := c.RW(m.DataSeg, v["unused_score_message"]+4) + 0x24
					for i := range got.digits {
						got.digits[i] = c.RB(m.DataSeg, dest+uint16(i))
					}
					got.frames = m.Frame
					m.Stop()
				}
				if why, err := m.Run(); err != nil || got.frames == 0 {
					t.Fatalf("slot 12: %s %v after %d", why, err, m.Frame)
				}
				return got
			}
			if want, got := run(false), run(true); got != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}
