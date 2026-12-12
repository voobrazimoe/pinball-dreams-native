//go:build recomp && pdnative

package engine

import (
	"testing"

	"pinballdreams/internal/dos"
	"pinballdreams/internal/port"
	"pinballdreams/internal/x86"
)

// The table packages may supply addresses and setup records only.
// Test the actual app registration path, separately from the oracle.
func TestNativeTableBindings(t *testing.T) {
	programs := tablePrograms()
	for _, p := range []dos.Program{programs.PD, programs.PD2} {
		c := x86.New()
		p.New(c)
		if len(c.Orig) != 0 || len(c.Funcs) != 0 {
			t.Fatal("generated table routines present")
		}
		if p.DataSeg != p.Segs["table_data"] {
			t.Fatal("wrong table data segment")
		}
		if _, err := port.Install(c, p); err != nil {
			t.Fatal(err)
		}
		if len(c.Funcs) != len(port.Routines) {
			t.Fatalf("installed %d handlers, want %d", len(c.Funcs), len(port.Routines))
		}
		for _, name := range port.Routines {
			if c.Funcs[p.Names[name]] == nil {
				t.Fatalf("missing handler %s", name)
			}
		}
	}
}
