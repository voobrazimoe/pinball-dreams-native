package gamedata

import (
	"encoding/json"
	"errors"
	"image"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

func TestAmigaCollisionViews(t *testing.T) {
	const rowBytes = PlayfieldWidth / 8
	layer := func() *AmigaBitplanes {
		return &AmigaBitplanes{data: make([]byte, 3*rowBytes), rows: 1, planes: 3}
	}
	zone := func(id int, first byte) media.DreamsEventZone {
		return media.DreamsEventZone{Event: id, Kind: 20, Probe: "ball",
			Collision: &media.DreamsCollisionWrite{Offset: 2, Width: 2, Data: []byte{first, 0, 0, 0}}}
	}
	floorZones := []media.DreamsEventZone{zone(1, 0x80), zone(2, 0x40)}
	rampZones := []media.DreamsEventZone{zone(3, 0x20)}
	table := &AmigaTable{Floor: layer(), Ramps: layer(), Records: AmigaTableRecords{
		Zones: &media.DreamsZones{Floor: media.DreamsZoneLayer{Events: floorZones}, Ramps: &media.DreamsZoneLayer{Events: rampZones}},
	}}
	floor, err := table.WithCollisionEvents(false, []int{1, 2})
	if err != nil {
		t.Fatal(err)
	}
	ramp, err := floor.WithCollisionEvents(true, []int{3})
	if err != nil {
		t.Fatal(err)
	}
	if ramp.Floor.At(16, 0) != 0 || ramp.Floor.At(17, 0) != 1 || ramp.Ramps.At(18, 0) != 1 {
		t.Fatal("collision views did not apply the writes in order to the selected layers")
	}
	if table.Floor.At(17, 0) != 0 || floor.Ramps.At(18, 0) != 0 {
		t.Fatal("applying collision events changed an earlier view")
	}
	if _, err := floor.WithCollisionEvents(false, []int{1, 3}); err == nil ||
		floor.Floor.At(16, 0) != 0 || floor.Floor.At(17, 0) != 1 {
		t.Fatal("invalid event did not fail atomically")
	}
}

func TestAmigaImportedCollisionOracle(t *testing.T) {
	dir := os.Getenv("PD_AMIGA_COLLISION_TRACE")
	if dir == "" {
		t.Skip("no Amiga collision trace")
	}
	root := os.Getenv("PD_AMIGA_MEDIA")
	if root == "" {
		t.Fatal("set PD_AMIGA_MEDIA to the imported tables")
	}
	// Beat Box's last write restores the first group at the second serve.
	events := [4][]int{{4, 1, 0}, {13, 1, 0, 2}, {0, 1, 11}, {7}}
	for number, name := range AmigaTableNames {
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(filepath.Join(dir, name+".jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			trace := json.NewDecoder(f)
			table, err := LoadAmigaTable(root, number)
			if err != nil {
				t.Fatal(err)
			}
			var flippers [2]image.Rectangle
			for side := range flippers {
				mask, err := table.FlipperMask(side, 0)
				if err != nil {
					t.Fatal(err)
				}
				flippers[side] = mask.Bounds()
			}
			layer := table
			nextEvent := 0
			var steelServeWrites []int
			for {
				var frame amigaCollisionFrame
				err := trace.Decode(&frame)
				if errors.Is(err, io.EOF) {
					break
				}
				if err != nil {
					t.Fatal(err)
				}
				var actual [][3]int
				for _, change := range frame.Changes {
					off := change[0]
					if !amigaOracleFlipperByte(off, flippers) {
						actual = append(actual, change)
					}
				}
				if len(actual) == 0 {
					continue
				}
				// Steel Wheel has two first-serve writes outside the
				// regions covered by these zone descriptors.
				if number == 1 && frame.Frame < 270 {
					steelServeWrites = append(steelServeWrites, len(actual))
					continue
				}
				if nextEvent == len(events[number]) {
					t.Fatalf("frame %d: unexpected %d changed collision bytes", frame.Frame, len(actual))
				}
				id := events[number][nextEvent]
				nextEvent++
				next, err := layer.WithCollisionEvents(false, []int{id})
				if err != nil {
					t.Fatalf("frame %d: %v", frame.Frame, err)
				}
				var expected [][3]int
				for off, before := range layer.Floor.data {
					after := next.Floor.data[off]
					if before != after {
						expected = append(expected, [3]int{off, int(before), int(after)})
					}
				}
				if !slices.Equal(actual, expected) {
					at := 0
					for at < len(actual) && at < len(expected) && actual[at] == expected[at] {
						at++
					}
					t.Fatalf("frame %d, event %d: diff at change %d, PUAE %d bytes, import %d bytes",
						frame.Frame, id, at, len(actual), len(expected))
				}
				layer = next
			}
			if nextEvent != len(events[number]) {
				t.Errorf("matched %d of %d expected collision writes", nextEvent, len(events[number]))
			}
			if number == 1 && !slices.Equal(steelServeWrites, []int{3, 9}) {
				t.Errorf("Steel Wheel first-serve writes changed: %v", steelServeWrites)
			}
		})
	}
}

func amigaOracleFlipperByte(offset int, flippers [2]image.Rectangle) bool {
	const rowBytes = PlayfieldWidth / 8
	const stride = rowBytes * amigaCollisionPlanes
	y, plane, x := offset/stride, (offset%stride)/rowBytes, (offset%rowBytes)*8
	return plane < len(flippers) && image.Pt(x, y).In(flippers[plane])
}
