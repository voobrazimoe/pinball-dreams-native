package engine

import (
	"os"
	"testing"

	"pinballdreams/internal/gamedata"
)

func TestAmigaIgnitionShot(t *testing.T) {
	dir := os.Getenv("PD_AMIGA_MEDIA")
	if dir == "" {
		t.Skip("set PD_AMIGA_MEDIA to a local export with serve coordinates")
	}
	table, err := gamedata.LoadAmigaTable(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name        string
		hold        int
		reachesExit bool
	}{
		{"full", 50, true},
		{"short", 24, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			shot, err := NewAmigaShot(table)
			if err != nil {
				t.Fatal(err)
			}
			const release = 270
			var ready AmigaShotFrame
			var crossed, changed bool
			for i := range 340 {
				f, err := shot.Step(release-tc.hold <= i && i < release)
				if err != nil {
					t.Fatal(err)
				}
				if f.Frame != i {
					t.Fatalf("frame = %d, want %d", f.Frame, i)
				}
				switch i {
				case 0:
					if f.Phase != shotServing || f.Position != [2]float64{float64(table.Records.Serve.X), float64(table.Records.Serve.Y)} {
						t.Fatalf("serve did not start at the imported origin: %+v", f)
					}
				case release - 1:
					if f.Phase != shotReady || f.Velocity != [2]float64{} {
						t.Fatalf("ball moved before release: %+v", f)
					}
					ready = f
				case release + 1:
					if f.Phase != shotLaunching || f.Velocity[1] >= 0 || f.Position[1] >= ready.Position[1] {
						t.Fatalf("the spring did not launch the ball upward: %+v", f)
					}
				}
				for _, id := range f.Events {
					changed = changed || id == 4
				}
				crossed = crossed || f.Position[0] < 260
			}
			if crossed != tc.reachesExit || changed != tc.reachesExit {
				t.Errorf("lane exit = %t, lane write = %t, want %t", crossed, changed, tc.reachesExit)
			}
		})
	}
}
