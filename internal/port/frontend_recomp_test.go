//go:build recomp && !pdnative

package port

import (
	"fmt"
	"testing"

	"pinballdreams/internal/dos"
)

// TestPauseAndHighScore drives the ports that wait for keys: the pause
// (P), the quit question answered N, and the high score entry after the
// last ball with a record score. In PD.EXE these loops wait without
// frames; the ports must keep the frames running and end on the keys.
// nudge stands for the key_nudge binding in the key list below.
const nudge = 0x7F

func TestPauseAndHighScore(t *testing.T) {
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
				play(m, int64(table))
				inner := m.OnFrame
				vars := p.prog.Vars
				st := func() uint8 { return m.DataByte("game_state") & 0x0F }
				var seen [16]int
				press := map[int]uint8{}
				at := func(f int, code uint8) { press[f] = code }
				lost, pauseAt, entryAt, last := 0, 0, 0, uint8(0)
				var initials [3]byte
				typed := 0
				m.OnFrame = func(m *dos.Machine) bool {
					s := st()
					seen[s]++
					if pauseAt == 0 && s == 5 && m.Frame > 2400 {
						pauseAt = m.Frame
						at(m.Frame, 0x19)     // P
						at(m.Frame+100, 0x01) // Esc: quit question
						at(m.Frame+150, 0x31) // N
						at(m.Frame+200, 0x1E) // any key: play on
					}
					if s == 6 && last != 6 {
						lost++
						if lost == 3 {
							r := b.rw(b.v.playerRecord)
							// a record score that the bonus count cannot overflow
							m.C.WB(m.DataSeg, r+5, 0x50)
						}
					}
					if s == 7 && last != 7 {
						for _, k := range flipperKeys {
							m.SetBinding(k, false) // play() releases them no more
						}
					}
					// a ball stuck on the table for long is taken as lost
					if s == 5 && seen[5]%15000 == 0 {
						m.C.WB(m.DataSeg, vars["ball_lost"], 0xFF)
					}
					last = s
					// the entry: M and S typed, then nudge takes the letter shown (the first)
					if s == 7 && m.C.RB(m.DataSeg, vars["text_column"]) >= 0x10 && m.C.RB(m.DataSeg, vars["text_column"]) <= 0x12 && m.Frame%30 == 0 {
						if entryAt == 0 {
							entryAt = m.Frame
						}
						at(m.Frame, [...]uint8{0x32, 0x1F, nudge, nudge, nudge}[min(typed, 4)])
						typed++
					}
					if code, ok := press[m.Frame]; ok {
						if code&0x7F == nudge {
							m.SetBinding("key_nudge", code&0x80 == 0)
							if code&0x80 == 0 {
								press[m.Frame+8] = code | 0x80
							}
						} else if code&0x80 != 0 {
							m.SetKey(code&0x7F, false)
						} else {
							m.SetKey(code, true)
							press[m.Frame+8] = code | 0x80 // the entry reads the keys every 6 frames
						}
					}
					// no random flipper presses in the pause or the entry
					if (pauseAt == 0 || m.Frame < pauseAt || m.Frame > pauseAt+210) && s != 7 {
						inner(m)
					}
					if lost >= 3 && s == 2 {
						row := p.prog.Vars["hiscore_table"] + uint16(table)*0x24
						for i := range initials {
							initials[i] = m.C.RB(m.DataSeg, row+uint16(i))
						}
						return false
					}
					return m.Frame < 60000
				}
				why, err := m.Run()
				if err != nil {
					t.Fatal(err)
				}
				t.Logf("stopped at frame %d (%s), state %d, states seen %v", m.Frame, why, st(), seen)
				if seen[8] < 150 {
					t.Errorf("paused %d frames, want the frames to run through the pause", seen[8])
				}
				if lost < 3 || entryAt == 0 {
					t.Fatalf("lost %d balls, high score entry at frame %d", lost, entryAt)
				}
				letter := m.C.RB(m.DataSeg, vars["letter_set"])
				if initials != [3]byte{'M', 'S', letter} {
					t.Errorf("first row initials %q, want MS%c", initials[:], letter)
				}
				t.Logf("paused %d frames, entry at %d, back to attract at %d", seen[8], entryAt, m.Frame)
			})
		}
	}
}
