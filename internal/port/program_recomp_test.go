//go:build recomp && !pdnative

package port

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"pinballdreams/internal/dos"
)

func TestTableKeyboard(t *testing.T) {
	for _, p := range programs(t) {
		t.Run(p.label, func(t *testing.T) {
			type state struct {
				keys  [32]byte
				flags uint16
			}
			run := func(native bool) []state {
				m, err := dos.Load(p.exe, p.prog, 0)
				if err != nil {
					t.Fatal(err)
				}
				c := m.C
				if native {
					if _, err := Install(c, p.prog); err != nil {
						t.Fatal(err)
					}
				}
				var states []state
				for _, scan := range []byte{0x2a, 0x36, 0xaa, 0xb6, 0xe0, 0x2a, 0xe0, 0x4b, 0xe0, 0xcb, 0xe0, 0xb6, 0x1d, 0x9d} {
					c.In = func(port uint16) byte {
						if port != 0x60 {
							t.Fatalf("port %x", port)
						}
						return scan
					}
					sp := c.SP
					c.Push(c.Flags())
					c.Push(c.CS)
					c.Push(0x1234)
					c.Call(p.prog.Names["keyboard_interrupt_handler"])
					if c.SP != sp || c.Ret != 0x1234 {
						t.Fatal("bad interrupt return")
					}
					s := state{flags: c.Flags()}
					for i := range s.keys {
						s.keys[i] = c.RB(m.DataSeg, p.prog.Vars["key_state"]+uint16(i))
					}
					states = append(states, s)
				}
				return states
			}
			want, got := run(false), run(true)
			for i, s := range want {
				if got[i] != s {
					t.Fatalf("key state after byte %d differs", i)
				}
			}
		})
	}
}

// A missing detail file must follow the program's normal error exit.
// Use an isolated copy of the input program with no table files.
func TestTableStartupFailure(t *testing.T) {
	for _, p := range programs(t) {
		t.Run(p.label, func(t *testing.T) {
			data, err := os.ReadFile(p.exe)
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), filepath.Base(p.exe))
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			run := func(native bool, args string) string {
				m, err := dos.LoadArgs(path, p.prog, args)
				if err != nil {
					t.Fatal(err)
				}
				m.Root, m.Saves = t.TempDir(), t.TempDir()
				if native {
					if _, err := Install(m.C, p.prog); err != nil {
						t.Fatal(err)
					}
				}
				m.OnFrame = func(m *dos.Machine) bool { return m.Frame < 300 }
				why, err := m.Run()
				if err != nil || why != "exit 0" {
					t.Fatalf("startup %q: %s %v", args, why, err)
				}
				return fmt.Sprintf("%s after %d frames", why, m.Frame)
			}
			for _, args := range []string{"", " 0", "  3"} {
				if want, got := run(false, args), run(true, args); want != got {
					t.Errorf("startup %q: %s, want %s", args, got, want)
				}
			}
			run(true, " 4")
		})
	}
}
