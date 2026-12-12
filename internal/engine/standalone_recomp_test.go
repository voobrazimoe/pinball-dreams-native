//go:build recomp && pdnative

package engine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pinballdreams/internal/install"
	"pinballdreams/internal/options"
)

func TestStandaloneDOS(t *testing.T) {
	for id := 1; id <= 2; id++ {
		t.Run(fmt.Sprintf("DOS%d", id), func(t *testing.T) {
			key := fmt.Sprintf("PD_DOS%d_DIR", id)
			source := os.Getenv(key)
			if source == "" {
				t.Skip(key + " not set")
			}
			t.Setenv("PD_MENU", "")
			data, state := filepath.Join(t.TempDir(), "Data"), t.TempDir()
			if err := install.ImportNew(source, data); err != nil {
				t.Fatal(err)
			}
			if err := install.EnsureImport(source, data); err != nil {
				t.Fatal(err)
			}
			if !install.Imported(data) || install.Standalone(data) != id {
				t.Fatal("unrecognized import")
			}
			if err := filepath.WalkDir(data, func(path string, d os.DirEntry, err error) error {
				switch strings.ToUpper(filepath.Ext(path)) {
				case ".EXE", ".COM", ".SDR":
					t.Errorf("unexpected import %s", path)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
			// Run from a copy with no link back to the original source folder.
			copyDir := filepath.Join(t.TempDir(), "Copy")
			if err := install.ImportNew(data, copyDir); err != nil {
				t.Fatal(err)
			}
			data = copyDir
			p := tablePrograms()
			c, err := LoadCore(p, data, state, epoch)
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			e := c.e
			clock := menuClock(e)
			clock.run(sec)
			if !e.InMenu() || e.m.Sound.Player == nil {
				t.Fatal("missing selector or song")
			}
			title := bytes.Clone(e.Frame().Pix)
			saveShot(t, e, fmt.Sprintf("selector%d", id))
			e.Key(0x39)
			clock.run(2 * sec)
			if bytes.Equal(title, e.Frame().Pix) {
				t.Fatal("missing score page")
			}
			saveShot(t, e, fmt.Sprintf("scores%d", id))
			for i := range 4 {
				e.Key(0x3b + byte(i))
				clock.run(3 * sec)
				_, mode, tb, q := e.State()
				if q || int(tb) != 4*(id-1)+i || mode != ModeAttract || e.m.Sound.Player == nil {
					t.Fatalf("F%d table %d mode %d quit %v player %v", i+1, tb, mode, q, e.m.Sound.Player != nil)
				}
				e.Key(0x3b)
				clock.run(2 * sec)
				e.SetAction(Spring, true)
				clock.run(sec)
				e.SetAction(Spring, false)
				// Catch the first launch even on a short ball.
				for j := 0; j < 100 && e.m.DataByte("game_state") != 5; j++ {
					clock.run(sec / 20)
				}
				if e.m.DataByte("game_state") != 5 || e.Frame().Rect.Dy() != 200 {
					t.Fatalf("table %d failed launch, state %d", tb, e.m.DataByte("game_state"))
				}
				// Esc during play returns to attract. Esc there asks to quit.
				e.Key(1)
				clock.run(sec)
				e.Key(1)
				clock.run(sec)
				e.Key(0x15)
				clock.run(3 * sec)
				if !e.InMenu() {
					t.Fatalf("no return from table %d", tb)
				}
				if b, err := os.ReadFile(filepath.Join(state, fmt.Sprintf("DOS%d", id), install.Seeds[id-1])); err != nil || len(b) != 144 {
					t.Fatalf("scores: %v, %d bytes", err, len(b))
				}
			}
			e.Key(1)
			clock.run(sec)
			if !e.ended {
				t.Fatal("Esc did not quit")
			}
			t.Setenv("PD_MENU", "off")
			opt := bytes.Clone(options.Defaults)
			opt[12] = 2
			if err := os.WriteFile(filepath.Join(c.state, options.Name), opt, 0600); err != nil {
				t.Fatal(err)
			}
			saveTable(c.state, 4*(2-id)+3)
			direct, err := LoadCore(p, data, state, epoch)
			if err != nil {
				t.Fatal(err)
			}
			defer direct.Close()
			clock = menuClock(direct.e)
			clock.run(2 * sec)
			if direct.e.Table() != 4*(id-1)+3 || direct.Frame().Rect.Dy() != 200 {
				t.Fatal("wrong direct table or resolution")
			}
			direct.Key(0x0f)
			clock.run(2 * sec)
			if direct.e.Table() != 4*(id-1) || direct.e.ended {
				t.Fatal("Tab crossed editions")
			}
		})
	}
}
