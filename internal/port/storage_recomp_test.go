//go:build recomp && !pdnative

package port

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/options"
)

// Run the two readers on a fresh machine with no seed files and again
// with per-user records. Never touch the installed CD or real save folder.
func TestStorageRecords(t *testing.T) {
	for _, p := range programs(t) {
		for _, override := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s-override-%t", p.label, override), func(t *testing.T) {
				run := func(native bool) ([]byte, []byte) {
					m, err := dos.Load(p.exe, p.prog, 0)
					if err != nil {
						t.Fatal(err)
					}
					m.Root, m.Saves = t.TempDir(), t.TempDir()
					if override {
						record := bytes.Clone(options.Defaults)
						record[0], record[1] = 2, 2
						scores := "HISCORES.PD1"
						if p.label == "PD2" {
							scores = "HISCORES.PD2"
						}
						for name, data := range map[string][]byte{options.Name: record, scores: bytes.Repeat([]byte{0x42}, highScoreSize)} {
							if err := os.WriteFile(filepath.Join(m.Saves, name), data, 0600); err != nil {
								t.Fatal(err)
							}
						}
					}
					c := m.C
					c.DS, c.ES = m.DataSeg, m.DataSeg
					if native {
						if _, err := Install(c, p.prog); err != nil {
							t.Fatal(err)
						}
					}
					for _, name := range []string{"load_options", "load_hiscores"} {
						c.Push(0)
						c.Call(p.prog.Names[name])
						if c.Resume(0) {
							t.Fatalf("%s did not return", name)
						}
					}
					data := func(name string, n int) []byte {
						off := int(m.DataSeg)*16 + int(p.prog.Vars[name])
						return bytes.Clone(c.Mem[off : off+n])
					}
					return data("options", len(options.Defaults)+1), data("hiscore_table", highScoreSize)
				}
				wantOptions, wantScores := run(false)
				gotOptions, gotScores := run(true)
				if !bytes.Equal(gotOptions, wantOptions) || !bytes.Equal(gotScores, wantScores) {
					t.Fatal("options or scores differ from reference")
				}
				if override {
					if gotOptions[0] != 5 || gotOptions[1] != 2 || !bytes.Equal(gotScores, bytes.Repeat([]byte{0x42}, highScoreSize)) {
						t.Fatal("saved records ignored")
					}
				} else if gotOptions[0] != 3 {
					t.Fatal("expected three balls by default")
				}
			})
		}
	}
}
