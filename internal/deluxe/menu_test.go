package deluxe_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/deluxe"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/options"
)

func load(t *testing.T, prog dos.Program) *dos.Machine {
	t.Helper()
	root := os.Getenv("PD_GAME_DIR")
	if root == "" {
		t.Skip("set PD_GAME_DIR to a Deluxe installation")
	}
	dir, err := assets.FindFile(root, "DELUXE")
	if err != nil {
		t.Fatal(err)
	}
	path, err := assets.Find(dir, "DDPCMAIN.EXE")
	if err != nil {
		t.Fatal(err)
	}
	m, err := dos.LoadArgs(path, prog, "")
	if err != nil {
		t.Fatal(err)
	}
	m.Sound = dos.NewSound()
	m.Mouse.Present = true
	m.Saves = t.TempDir()
	return m
}

func TestTableShortcuts(t *testing.T) {
	for i := range 8 {
		t.Run(fmt.Sprintf("F%d", i+1), func(t *testing.T) {
			m := load(t, deluxe.Program())
			if m.Prog.New != nil || len(m.C.Funcs) != 0 {
				t.Fatal("menu installed CPU routines")
			}
			var events []string
			m.Exec = func(m *dos.Machine, path, tail string) error {
				events = append(events, strings.ToUpper(filepath.Base(path))+" "+tail)
				return nil
			}
			m.OnFrame = func(m *dos.Machine) bool {
				switch m.Frame {
				case 100, 104:
					m.SetKey(byte(0x3b+i), m.Frame == 100)
				case 400, 404:
					m.SetKey(1, m.Frame == 400)
				}
				return m.Frame < 500
			}
			why, err := m.Run()
			if err != nil || why != "exit 0" {
				t.Fatalf("%s: %v", why, err)
			}
			game := "PD.EXE"
			if i >= 4 {
				game = "PD2.EXE"
			}
			want := fmt.Sprintf("DDPCINTR.EXE 2,DDFLIPLY.EXE 0,DDFLIPLY.EXE %d,%s %d", i+1, game, i%4)
			if got := strings.Join(events, ","); got != want {
				t.Fatalf("got %s, want %s", got, want)
			}
		})
	}
}

func TestOptionsCancel(t *testing.T) {
	m := load(t, deluxe.Program())
	m.OnSave = func(string) { t.Error("cancel notified the launcher") }
	m.OnFrame = func(m *dos.Machine) bool {
		switch m.Frame {
		case 100, 104:
			m.SetKey(0x44, m.Frame == 100)
		case 250, 350:
			x, y := 580, 160
			if m.Frame == 350 {
				x, y = 380, 183
			}
			m.Mouse.Move(x-m.Mouse.X, y-m.Mouse.Y)
			m.Mouse.Buttons = 1
		case 254, 354:
			m.Mouse.Buttons = 0
		}
		return m.Frame < 500
	}
	if _, err := m.Run(); err != nil {
		t.Fatal(err)
	}
	if m.VGA.CRTC[0x18] != 0x78 {
		t.Fatal("cancel did not return to the selector")
	}
	if _, err := os.Stat(filepath.Join(m.Saves, options.Name)); !os.IsNotExist(err) {
		t.Fatalf("cancel changed options: %v", err)
	}
}

// Reject a duplicate and preserve the original
// byte-index/bit-mask encoding, including an extended cursor key.
func TestDefineKeysOnce(t *testing.T) {
	m := load(t, deluxe.Program())
	saved := 0
	m.OnSave = func(path string) {
		saved++
		if path != filepath.Join(m.Saves, options.Name) {
			t.Errorf("unexpected save %s", path)
		}
	}
	m.OnFrame = func(m *dos.Machine) bool {
		f := m.Frame
		if f == 100 || f == 104 {
			m.SetKey(0x44, f == 100)
		}
		for i, key := range []byte{0x1e, 0x1e, 0x1f, 0x20, 0xd0} {
			start := 350 + 20*i
			if f == start || f == start+4 {
				m.SetKey(key, f == start)
			}
		}
		switch f {
		case 250, 550:
			x, y := 580, 132
			if f == 550 {
				x, y = 270, 183
			}
			m.Mouse.Move(x-m.Mouse.X, y-m.Mouse.Y)
			m.Mouse.Buttons = 1
		case 254, 554:
			m.Mouse.Buttons = 0
		}
		return f < 700
	}
	if _, err := m.Run(); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(m.Saves, options.Name))
	if err != nil {
		t.Fatal(err)
	}
	if saved != 1 || len(b) != 13 || !bytes.Equal(b[4:12], []byte{3, 64, 3, 128, 4, 1, 26, 1}) {
		t.Fatalf("save count %d record % x", saved, b)
	}
}
