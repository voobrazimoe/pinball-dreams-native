package gamedata

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"io"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

type amigaCollisionFrame struct {
	Frame   int
	Ball    [4]int // sprite origin X, Y, followed by the two velocities
	Changes [][3]int
}

func TestAmigaIgnitionLaunchCollisionOracle(t *testing.T) {
	dir := os.Getenv("PD_AMIGA_COLLISION_TRACE")
	if dir == "" {
		t.Skip("no Amiga collision trace")
	}
	root := os.Getenv("PD_AMIGA_MEDIA")
	if root == "" {
		t.Fatal("set PD_AMIGA_MEDIA to the imported tables")
	}
	table, err := LoadAmigaTable(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	if table.Records.Zones == nil {
		t.Fatal("Ignition is missing imported event zones")
	}
	zones := make(map[int]media.DreamsEventZone)
	for _, zone := range table.Records.Zones.Floor.Events {
		if zone.Probe == "ball" && zone.Kind == 20 {
			zones[zone.Event] = zone
		}
	}
	rest, err := table.FloorWithFlippers(0, 0)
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

	type transition struct {
		event, byteCount int
		bounds           image.Rectangle
		kinds            map[[2]uint8]int
	}
	launch := []transition{
		{4, 14, image.Rect(265, 33, 272, 40), map[[2]uint8]int{{6, 0}: 13}},
		{1, 36, image.Rect(252, 33, 265, 46), map[[2]uint8]int{{0, 5}: 46}},
		{0, 41, image.Rect(96, 33, 114, 46), map[[2]uint8]int{{0, 5}: 46, {6, 0}: 5}},
	}
	for _, scenario := range []struct {
		name        string
		transitions []transition
	}{
		{"Ignition", launch},
		{"Ignition-short", nil},
		{"Ignition-medium", launch[:1]},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			f, err := os.Open(filepath.Join(dir, scenario.name+".jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			trace := json.NewDecoder(f)
			floor := *rest
			floor.data = bytes.Clone(rest.data)
			var previous amigaCollisionFrame
			nextEvent := 0
			for number := -1; number <= 1800; number++ {
				var frame amigaCollisionFrame
				if err := trace.Decode(&frame); err != nil {
					t.Fatalf("read frame %d: %v", number, err)
				}
				if frame.Frame != number {
					t.Fatalf("expected frame %d, got %d", number, frame.Frame)
				}
				before := previous
				previous = frame
				byteCount, bounds, kinds := applyAmigaOracleFloorChanges(t, frame, &floor, flippers)
				if byteCount == 0 {
					continue
				}
				if number <= 270 || nextEvent == len(scenario.transitions) {
					t.Fatalf("frame %d: unexpected %d changed floor bytes in %v", number, byteCount, bounds)
				}
				want := scenario.transitions[nextEvent]
				nextEvent++
				zone, ok := zones[want.event]
				inside := func(ball [4]int) bool {
					// The original zone routine probes the sprite origin plus (8, 8).
					x, y := ball[0]+8, ball[1]+8
					return zone.Left <= x && x <= zone.Right && zone.Top <= y && y <= zone.Bottom
				}
				if !ok || inside(before.Ball) || !inside(frame.Ball) {
					t.Errorf("frame %d: change did not coincide with entry into ball zone %d", number, want.event)
				}
				if byteCount != want.byteCount || bounds != want.bounds || !maps.Equal(kinds, want.kinds) {
					t.Errorf("frame %d, ball zone %d: got %d bytes in %v with kind transitions %v",
						number, want.event, byteCount, bounds, kinds)
				}
			}
			if nextEvent != len(scenario.transitions) {
				t.Errorf("observed %d of %d expected floor transitions", nextEvent, len(scenario.transitions))
			}
			var extra amigaCollisionFrame
			if err := trace.Decode(&extra); !errors.Is(err, io.EOF) {
				t.Fatalf("unexpected data after the last trace frame: %v", err)
			}
		})
	}
}

func applyAmigaOracleFloorChanges(t *testing.T, frame amigaCollisionFrame, floor *AmigaBitplanes, flippers [2]image.Rectangle) (int, image.Rectangle, map[[2]uint8]int) {
	t.Helper()
	const rowBytes = PlayfieldWidth / 8
	stride := rowBytes * floor.planes
	changed := make(map[image.Point]uint8)
	count, lastOffset := 0, -1
	for _, delta := range frame.Changes {
		offset, before, after := delta[0], delta[1], delta[2]
		if offset <= lastOffset || offset >= len(floor.data) || before < 0 || before > 255 ||
			after < 0 || after > 255 || before == after {
			t.Fatalf("frame %d: invalid floor change %v", frame.Frame, delta)
		}
		lastOffset = offset
		y, plane, x := offset/stride, (offset%stride)/rowBytes, (offset%rowBytes)*8
		if plane < len(flippers) && image.Pt(x, y).In(flippers[plane]) {
			continue
		}
		if floor.data[offset] != byte(before) {
			t.Fatalf("frame %d: prior floor byte differs at offset %d", frame.Frame, offset)
		}
		for bit := range 8 {
			point := image.Pt(x+bit, y)
			_, seen := changed[point]
			if !seen && (before^after)&(0x80>>bit) != 0 {
				changed[point] = floor.At(point.X, point.Y)
			}
		}
		floor.data[offset] = byte(after)
		count++
	}
	var bounds image.Rectangle
	kinds := make(map[[2]uint8]int)
	for point, before := range changed {
		bounds = bounds.Union(image.Rectangle{Min: point, Max: point.Add(image.Pt(1, 1))})
		kinds[[2]uint8{before, floor.At(point.X, point.Y)}]++
	}
	return count, bounds, kinds
}
