//go:build recomp && !pdnative

package port

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/install"
)

// Audio callbacks run during mixing. Play the same inputs on two independent
// machines so neither the player position nor the frame clock advances twice.
func TestTableAudio(t *testing.T) {
	type state struct {
		PCM           [32]byte
		Order, Volume int
		Music         [5]byte
		Requests      [8]byte
	}
	progs := programs(t)
	stage := t.TempDir()
	if err := install.Copy(os.Getenv("PD_GAME_DIR"), stage); err != nil {
		t.Fatal(err)
	}
	for _, p := range progs {
		dir := filepath.Join(stage, filepath.Base(filepath.Dir(p.exe)))
		data, err := assets.Find(dir, filepath.Base(p.exe))
		if err != nil {
			t.Fatal(err)
		}
		for table := range 4 {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				const ticks = 3100
				ref := make([]state, ticks)
				for _, path := range []string{p.exe, data} {
					native := path == data
					m, err := dos.Load(path, p.prog, table)
					if err != nil {
						t.Fatal(err)
					}
					m.Sound = dos.NewSound()
					m.Saves = t.TempDir()
					if native {
						if _, err := Install(m.C, p.prog); err != nil {
							t.Fatal(err)
						}
					}
					play(m, int64(table))
					input := m.OnFrame
					samples, loud := 0, 0
					all := sha256.New()
					m.OnFrame = func(m *dos.Machine) bool {
						input(m)
						exerciseAudio(m)
						end := int(float64(m.Frame) * 48000 / 70.086)
						pcm := m.Sound.Render(end - samples)
						samples = end
						all.Write(pcm)
						for _, b := range pcm {
							if b != 0 {
								loud++
							}
						}
						got := state{PCM: sha256.Sum256(pcm), Volume: m.Sound.Volume}
						if m.Sound.Player != nil {
							got.Order = m.Sound.Player.Order
						}
						for i := range got.Music {
							got.Music[i] = m.C.RB(p.prog.Segs["music_state"], uint16(i))
						}
						for i := range got.Requests {
							got.Requests[i] = m.C.RB(m.DataSeg, p.prog.Vars["fade_direction"]+uint16(i))
						}
						at := m.Frame - 1
						if !native {
							ref[at] = got
						} else if ref[at] != got {
							t.Errorf("tick %d: got %+v, want %+v", m.Frame, got, ref[at])
							return false
						}
						return m.Frame < ticks
					}
					if why, err := m.Run(); err != nil || m.Frame != ticks || loud == 0 {
						t.Fatalf("tick %d, nonzero bytes %d: %s %v", m.Frame, loud, why, err)
					}
					t.Logf("native=%v PCM=%x", native, all.Sum(nil))
				}
			})
		}
	}
}

// Force queue contention and both fade directions during attract mode,
// then let normal gameplay exercise the table's own sound requests.
func exerciseAudio(m *dos.Machine) {
	set := func(name string, x byte) { m.C.WB(m.DataSeg, m.Prog.Vars[name], x) }
	switch m.Frame {
	case 250:
		set("music_request", 0)
		set("music_track_request", 2)
		set("effect_request", 1)
	case 254:
		set("music_track_request", 3)
	case 260:
		set("music_track_request", 0)
	case 330:
		set("music_request", 0x80)
	case 332:
		set("effect_request", 2)
	case 360:
		set("fade_direction", 1)
	case 410:
		set("music_enabled", 0)
		set("music_track_request", 3)
		set("music_request", 0)
	case 415:
		set("music_enabled", 1)
		set("music_track_request", 0x80)
	case 420:
		set("effect_request", 0x80)
	}
}
