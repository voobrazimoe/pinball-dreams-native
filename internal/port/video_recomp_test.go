//go:build recomp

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

// Running video ports twice in-place would advance the display clock
// twice. Compare independent runs, including startup, text and play.
func TestImportedDisplay(t *testing.T) {
	programs := programs(t)
	stage := t.TempDir()
	if err := install.Copy(os.Getenv("PD_GAME_DIR"), stage); err != nil {
		t.Fatal(err)
	}
	for _, p := range programs {
		dir := filepath.Join(stage, filepath.Base(filepath.Dir(p.exe)))
		data, err := assets.Find(dir, filepath.Base(p.exe))
		if err != nil {
			t.Fatal(err)
		}
		for table := range 4 {
			t.Run(fmt.Sprintf("%s-%d", p.label, table), func(t *testing.T) {
				type snapshot struct {
					index  [32]byte
					dac    [256][3]byte
					crtc   [25]byte
					planes [4][32]byte
				}
				var ref []snapshot
				for _, name := range []string{p.exe, data} {
					m, err := dos.Load(name, p.prog, table)
					if err != nil {
						t.Fatal(err)
					}
					m.Saves = t.TempDir()
					if name == data {
						if _, err := Install(m.C, p.prog); err != nil {
							t.Fatal(err)
						}
					}
					play(m, int64(table))
					input := m.OnFrame
					m.OnFrame = func(m *dos.Machine) bool {
						input(m)
						base := int(p.prog.Segs["collision_index"]) * 16
						s := snapshot{index: sha256.Sum256(m.C.Mem[base : base+2048]), dac: m.VGA.DAC, crtc: m.VGA.CRTC}
						if m.Frame <= 50 || m.Frame%37 == 0 {
							for i := range s.planes {
								s.planes[i] = sha256.Sum256(m.VGA.Planes[i][:])
							}
						}
						if name == p.exe {
							ref = append(ref, s)
						} else if s != ref[m.Frame-1] {
							t.Errorf("frame %d: index=%t palette=%t CRTC=%t planes=%t", m.Frame, s.index != ref[m.Frame-1].index, s.dac != ref[m.Frame-1].dac, s.crtc != ref[m.Frame-1].crtc, s.planes != ref[m.Frame-1].planes)
							return false
						}
						return m.Frame < 2500
					}
					if why, err := m.Run(); err != nil || m.Frame != 2500 {
						t.Fatalf("frame %d: %s %v", m.Frame, why, err)
					}
				}
			})
		}
	}
}
