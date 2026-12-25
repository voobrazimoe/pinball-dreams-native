package dos

import (
	"os"
	"path/filepath"
	"testing"

	"pinballdreams/internal/x86"
)

// A save replaces the old file only when the program closes it, and a
// program that stops before that leaves the old one and no litter.
func TestSaveIsWhole(t *testing.T) {
	root, saves := t.TempDir(), t.TempDir()
	score := filepath.Join(saves, "HISCORES.PD1")
	if err := os.WriteFile(score, []byte("old scores"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, closes := range []bool{false, true} {
		m := &Machine{C: x86.New(), Root: root, cwd: root, Saves: saves, files: map[uint16]*file{}, nextHandle: 5}
		c := m.C
		copy(c.Mem[0x10000:], "HISCORES.PD1\x00")
		copy(c.Mem[0x10100:], "new")
		call := func(ax uint16) {
			c.AX, c.DS = ax, 0x1000
			m.int21()
			if c.CF {
				t.Fatalf("int 21h %04X failed: %d", ax, c.AX)
			}
		}
		saved := func() string { b, _ := os.ReadFile(score); return string(b) }
		m.Prog.Run = func(*Machine) error {
			c.DX = 0
			call(0x3C00)
			c.BX = c.AX
			c.DX, c.CX = 0x100, 3
			call(0x4000)
			if got := saved(); got != "old scores" {
				t.Errorf("during the save the file holds %q", got)
			}
			if closes {
				call(0x3E00)
			}
			return nil
		}
		if _, err := m.Run(); err != nil {
			t.Fatal(err)
		}
		want := "old scores"
		if closes {
			want = "new"
		}
		if got := saved(); got != want {
			t.Errorf("closed %v: the file holds %q, want %q", closes, got, want)
		}
		if ents, _ := os.ReadDir(saves); len(ents) != 1 {
			t.Errorf("closed %v: %d files in the saves folder", closes, len(ents))
		}
	}
}
