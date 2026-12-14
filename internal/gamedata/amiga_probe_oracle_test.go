package gamedata

import "testing"

type amigaContactProbe struct {
	Ramp    bool
	X, Y    int
	Kind    uint8
	EndKind uint8
}

type amigaContactChecks struct {
	previous              amigaCollisionFrame
	sampled, duringStroke int
}

func (c *amigaContactChecks) observe(t *testing.T, frame amigaCollisionFrame, table *AmigaTable, ramp bool) {
	t.Helper()
	previous := c.previous
	c.previous = frame
	probe, older := frame.Probe, previous.Probe
	// A probe can remain in RAM for many frames. Count new positions or
	// kinds during play and the rising part of the serve. A layer switch
	// can happen after the original writes the probe.
	if probe == nil || older == nil || probe.Ramp != ramp || probe.Ramp != older.Ramp ||
		(frame.Mode != 1 && (frame.Mode != 5 || frame.Ball[3] >= 0)) ||
		(probe.X == older.X && probe.Y == older.Y && probe.Kind == older.Kind) {
		return
	}
	layer := table.Ramps
	if !ramp {
		var err error
		layer, err = table.FloorWithFlippers(frame.Flippers[0], frame.Flippers[1])
		if err != nil {
			t.Fatal(err)
		}
	}
	if layer == nil || probe.X < 0 || probe.X >= PlayfieldWidth || probe.Y < 0 || probe.Y >= layer.rows {
		t.Fatalf("frame %d: invalid contact probe at (%d,%d), ramp %t", frame.Frame, probe.X, probe.Y, ramp)
	}
	if got := layer.At(probe.X, probe.Y); got != probe.EndKind {
		t.Fatalf("frame %d: imported collision at (%d,%d) = %d, PUAE map = %d",
			frame.Frame, probe.X, probe.Y, got, probe.EndKind)
	}
	c.sampled++
	if probe.Kind == probe.EndKind {
		return
	}
	if ramp || !contactDuringStroke(t, table, probe, previous.Flippers, frame.Flippers) {
		t.Fatalf("frame %d: no matching pose for original probe (%d,%d) kind %d, poses %v → %v",
			frame.Frame, probe.X, probe.Y, probe.Kind, previous.Flippers, frame.Flippers)
	}
	c.duringStroke++
}

func contactDuringStroke(t *testing.T, table *AmigaTable, probe *amigaContactProbe, before, after [2]int) bool {
	t.Helper()
	// The frame edge only records the final pose. Check the original
	// probe against the imported poses traversed between frame edges.
	for left := min(before[0], after[0]); left <= max(before[0], after[0]); left++ {
		for right := min(before[1], after[1]); right <= max(before[1], after[1]); right++ {
			floor, err := table.FloorWithFlippers(left, right)
			if err != nil {
				t.Fatal(err)
			}
			if floor.At(probe.X, probe.Y) == probe.Kind {
				return true
			}
		}
	}
	return false
}

func (c amigaContactChecks) require(t *testing.T, samples, strokes int) {
	t.Helper()
	if c.sampled < samples || c.duringStroke < strokes {
		t.Fatalf("got %d contact probes and %d during a stroke, need at least %d and %d. Record a fresh --collision-trace",
			c.sampled, c.duringStroke, samples, strokes)
	}
	t.Logf("%d new contact probes including %d during a stroke", c.sampled, c.duringStroke)
}
