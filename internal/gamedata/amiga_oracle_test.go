package gamedata

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestAmigaCollisionOracle(t *testing.T) {
	media, snapshots := os.Getenv("PD_AMIGA_MEDIA"), os.Getenv("PD_AMIGA_COLLISION_SNAPSHOTS")
	if media == "" && snapshots == "" {
		t.Skip("no Amiga media or oracle snapshots")
	}
	if media == "" || snapshots == "" {
		t.Fatal("set both PD_AMIGA_MEDIA and PD_AMIGA_COLLISION_SNAPSHOTS")
	}
	for number, name := range AmigaTableNames {
		t.Run(name, func(t *testing.T) {
			table, err := LoadAmigaTable(media, number)
			if err != nil {
				t.Fatal(err)
			}
			read := func(pose string) []byte {
				t.Helper()
				data, err := os.ReadFile(filepath.Join(snapshots, name, pose+".bin"))
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
			floor, err := table.FloorWithFlippers(0, 0)
			if err != nil {
				t.Fatal(err)
			}
			// Chip RAM contains the initialized floor, the optional ramp
			// layer, and a live pointer before the ball occlusion planes.
			expected := bytes.Clone(floor.data)
			if table.Ramps != nil {
				expected = append(expected, table.Ramps.data...)
				if table.RampOcclusion == nil {
					t.Fatal("the imported table is missing ramp occlusion")
				}
			}
			live := read("rest")
			occlusion := bytes.Clone(table.BallOcclusion.data)
			if table.RampOcclusion != nil {
				occlusion = append(occlusion, table.RampOcclusion.data...)
			}
			if len(live) != len(expected)+4+len(occlusion) {
				t.Fatalf("unexpected rest snapshot size %d", len(live))
			}
			if !bytes.Equal(live[:len(expected)], expected) {
				t.Error("initialized floor or ramp collision planes differ from chip RAM")
			}
			if !bytes.Equal(live[len(expected)+4:], occlusion) {
				t.Error("ball occlusion planes differ from chip RAM")
			}
			for _, pose := range []struct {
				name        string
				left, right int
			}{
				{"left", 16, 0}, {"right", 0, 16},
			} {
				floor, err := table.FloorWithFlippers(pose.left, pose.right)
				if err != nil {
					t.Fatal(err)
				}
				live := read(pose.name)
				if len(live) != len(floor.data) {
					t.Fatalf("unexpected %s snapshot size %d", pose.name, len(live))
				}
				// During play, events can alter unrelated parts of the
				// floor. Compare the two flipper regions and their planes.
				for side, flipperPose := range [2]int{pose.left, pose.right} {
					mask, err := table.FlipperMask(side, flipperPose)
					if err != nil {
						t.Fatal(err)
					}
					bounds := mask.Bounds()
					const rowBytes = PlayfieldWidth / 8
					for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
						start := (y*floor.planes+side)*rowBytes + bounds.Min.X/8
						end := start + bounds.Dx()/8
						if !bytes.Equal(live[start:end], floor.data[start:end]) {
							t.Errorf("%s snapshot: flipper %d differs at row %d", pose.name, side, y)
							break
						}
					}
				}
			}
		})
	}
}
