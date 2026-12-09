package gamedata

import (
	"os"
	"testing"
)

// The tests need the player's own installation: set PD_GAME_DIR to the
// folder that holds DREAMS1 and DREAMS2.
func gameDir(t *testing.T) string {
	d := os.Getenv("PD_GAME_DIR")
	if d == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	return d
}

func TestLoadAllTables(t *testing.T) {
	root := gameDir(t)
	for p := range Programs {
		for n := 0; n < 4; n++ {
			tb, err := Load(root, p, n)
			if err != nil {
				t.Fatalf("%s table %d: %v", Programs[p].Name, n, err)
			}
			cells := 0
			for _, row := range tb.Floor {
				cells += len(row)
			}
			if cells == 0 {
				t.Errorf("%s table %d: empty floor layer", Programs[p].Name, n)
			}
			if w, ok := tb.Var(Programs[p].Vars.MirrorWidth); !ok || w < 0x100 {
				t.Errorf("%s table %d: mirror width %X", Programs[p].Name, n, w)
			}
		}
	}
}
