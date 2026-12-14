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
	floorTargets := []media.DreamsTargetGroup{{Targets: []media.DreamsTargetZone{
		{Kind: 1, CollisionReset: zone(0, 0x20).Collision},
	}}}
	table := &AmigaTable{Floor: layer(), Ramps: layer(), Records: AmigaTableRecords{
		Zones: &media.DreamsZones{
			Floor: media.DreamsZoneLayer{Events: floorZones, Targets: floorTargets},
			Ramps: &media.DreamsZoneLayer{Events: rampZones},
		},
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
	reset, err := floor.WithCollisionTargetsReset(false)
	if err != nil {
		t.Fatal(err)
	}
	if reset.Floor.At(17, 0) != 0 || reset.Floor.At(18, 0) != 1 || floor.Floor.At(17, 0) != 1 {
		t.Fatal("resetting the target did not replace the previously applied collision write")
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
			flippers := amigaOracleFlipperBounds(t, table)
			layer := table
			var contacts amigaContactChecks
			nextEvent := 0
			nextReset := 0
			var resets [][][3]int
			if number == 1 {
				layer, resets = steelWheelTargetReset(t, table)
			}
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
					contacts.observe(t, frame, layer, false)
					continue
				}
				if number == 1 && frame.Frame < 270 {
					if nextReset == len(resets) || frame.Mode != 5 || !slices.Equal(actual, resets[nextReset]) {
						t.Fatalf("frame %d: unexpected Steel Wheel target reset %v", frame.Frame, actual)
					}
					nextReset++
					contacts.observe(t, frame, layer, false)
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
				expected := amigaCollisionDeltas(layer.Floor.data, next.Floor.data, 0)
				if !slices.Equal(actual, expected) {
					at := 0
					for at < len(actual) && at < len(expected) && actual[at] == expected[at] {
						at++
					}
					t.Fatalf("frame %d, event %d: diff at change %d, PUAE %d bytes, import %d bytes",
						frame.Frame, id, at, len(actual), len(expected))
				}
				layer = next
				contacts.observe(t, frame, layer, false)
			}
			if nextEvent != len(events[number]) {
				t.Errorf("matched %d of %d expected collision writes", nextEvent, len(events[number]))
			}
			if nextReset != len(resets) {
				t.Errorf("matched %d of %d expected target resets", nextReset, len(resets))
			}
			strokes := 0
			if number == 3 {
				strokes = 3
			}
			contacts.require(t, 50, strokes)
		})
	}
}

func steelWheelTargetReset(t *testing.T, table *AmigaTable) (*AmigaTable, [][][3]int) {
	t.Helper()
	if table.Records.Zones == nil {
		t.Fatal("Steel Wheel is missing the imported target groups")
	}
	layer := table
	var changes [][][3]int
	for _, group := range table.Records.Zones.Floor.Targets {
		for _, target := range group.Targets {
			if target.CollisionReset == nil {
				continue
			}
			next, err := layer.withCollisionWrites(false, []*media.DreamsCollisionWrite{target.CollisionReset})
			if err != nil {
				t.Fatal(err)
			}
			if delta := amigaCollisionDeltas(layer.Floor.data, next.Floor.data, 0); len(delta) != 0 {
				changes = append(changes, delta)
			}
			layer = next
		}
	}
	if len(changes) != 2 || len(changes[0]) != 3 || len(changes[1]) != 9 {
		t.Fatalf("expected Steel Wheel's 3-byte and 9-byte target resets, got %v", changes)
	}
	reset, err := table.WithCollisionTargetsReset(false)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(layer.Floor.data, reset.Floor.data) {
		t.Fatal("resetting all targets produced a different floor than resetting them in sequence")
	}
	return reset, changes
}

func TestAmigaBeatBoxRampCollisionOracle(t *testing.T) {
	dir := os.Getenv("PD_AMIGA_COLLISION_TRACE")
	if dir == "" {
		t.Skip("no Amiga collision trace")
	}
	root := os.Getenv("PD_AMIGA_MEDIA")
	if root == "" {
		t.Fatal("set PD_AMIGA_MEDIA to the imported tables")
	}
	layer, err := LoadAmigaTable(root, 2)
	if err != nil {
		t.Fatal(err)
	}
	zones := make(map[int]media.DreamsEventZone)
	if layer.Records.Zones != nil && layer.Records.Zones.Ramps != nil {
		for _, zone := range layer.Records.Zones.Ramps.Events {
			if zone.Collision != nil {
				zones[zone.Event] = zone
			}
		}
	}
	f, err := os.Open(filepath.Join(dir, "BeatBox-ramp.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	trace := json.NewDecoder(f)
	expected := [...]struct {
		frame, event int
		ramp         bool
	}{
		{308, 0, false}, {311, 1, false}, {583, 17, true}, {1174, 11, false},
		{1338, 0, false}, {1589, 23, true}, {1613, 17, true},
	}
	flippers := amigaOracleFlipperBounds(t, layer)
	rest := layer.Ramps.data
	var firstShot []byte
	var floorContacts, rampContacts amigaContactChecks
	nextEvent := 0
	var previous amigaCollisionFrame
	for ordinal := -1; ordinal <= 1800; ordinal++ {
		var frame amigaCollisionFrame
		if err := trace.Decode(&frame); err != nil {
			t.Fatalf("read ramp trace frame %d: %v", ordinal, err)
		}
		if frame.Frame != ordinal {
			t.Fatalf("expected ramp trace frame %d, got %d", ordinal, frame.Frame)
		}
		before := previous
		previous = frame
		var actual [][3]int
		for _, change := range frame.Changes {
			if !amigaOracleFlipperByte(change[0], flippers) {
				actual = append(actual, change)
			}
		}
		if len(actual) == 0 {
			floorContacts.observe(t, frame, layer, false)
			rampContacts.observe(t, frame, layer, true)
			continue
		}
		if nextEvent == len(expected) || expected[nextEvent].frame != frame.Frame {
			t.Fatalf("frame %d: unexpected collision write of %d bytes", frame.Frame, len(actual))
		}
		event := expected[nextEvent]
		nextEvent++
		if event.ramp {
			zone, ok := zones[event.event]
			if !ok || before.ballIn(zone) || !frame.ballIn(zone) {
				t.Fatalf("frame %d: ramp write did not coincide with entry into ball zone %d", frame.Frame, event.event)
			}
		}
		next, err := layer.WithCollisionEvents(event.ramp, []int{event.event})
		if err != nil {
			t.Fatal(err)
		}
		if event.ramp {
			delta := amigaCollisionDeltas(layer.Ramps.data, next.Ramps.data, len(layer.Floor.data))
			if len(actual) != 104 || !slices.Equal(delta, actual) {
				t.Fatalf("frame %d, ramp event %d: PUAE %d bytes, import %d bytes, expected 104 matching bytes",
					frame.Frame, event.event, len(actual), len(delta))
			}
			if firstShot == nil {
				firstShot = next.Ramps.data
			} else if event.event == 23 {
				if !slices.Equal(rest, next.Ramps.data) {
					t.Fatal("zone 23 did not restore the initialized ramp")
				}
			} else if !slices.Equal(firstShot, next.Ramps.data) {
				t.Fatal("second visit to zone 17 did not restore the first-shot ramp")
			}
		} else if delta := amigaCollisionDeltas(layer.Floor.data, next.Floor.data, 0); !slices.Equal(delta, actual) {
			t.Fatalf("frame %d, floor event %d: PUAE wrote %d bytes, import wrote %d",
				frame.Frame, event.event, len(actual), len(delta))
		}
		layer = next
		floorContacts.observe(t, frame, layer, false)
		rampContacts.observe(t, frame, layer, true)
	}
	if nextEvent != len(expected) {
		t.Errorf("matched %d of %d expected collision writes", nextEvent, len(expected))
	}
	floorContacts.require(t, 125, 2)
	rampContacts.require(t, 150, 0)
}

func amigaCollisionDeltas(before, after []byte, base int) [][3]int {
	var delta [][3]int
	for off, value := range before {
		if next := after[off]; value != next {
			delta = append(delta, [3]int{off + base, int(value), int(next)})
		}
	}
	return delta
}

func amigaOracleFlipperByte(offset int, flippers [2]image.Rectangle) bool {
	const rowBytes = PlayfieldWidth / 8
	const stride = rowBytes * amigaCollisionPlanes
	y, plane, x := offset/stride, (offset%stride)/rowBytes, (offset%rowBytes)*8
	return plane < len(flippers) && image.Pt(x, y).In(flippers[plane])
}

func amigaOracleFlipperBounds(t *testing.T, table *AmigaTable) [2]image.Rectangle {
	t.Helper()
	var flippers [2]image.Rectangle
	for side := range flippers {
		mask, err := table.FlipperMask(side, 0)
		if err != nil {
			t.Fatal(err)
		}
		flippers[side] = mask.Bounds()
	}
	return flippers
}
