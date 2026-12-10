//go:build recomp

package engine

import (
	"os"
	"testing"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

func TestEngineRunsEveryTable(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	progs := Programs{
		PD:  dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
		PD2: dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	}
	// a host clock far from zero, like mach_absolute_time
	const epoch = 123456789 * int64(1e9)
	e, err := Load(progs, dir, 0, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	sec := int64(1e9)
	now := epoch
	var pcm int
	run := func(until int64) {
		for ; now < until; now += sec / 100 {
			e.Advance(now, func(p []byte) { pcm += len(p) })
		}
	}
	for table := 0; table < TableCount; table++ {
		if table > 0 {
			e.Key(0x0F) // Tab: next table
		}
		base := now
		pcm = 0
		run(base + 2*sec)
		e.Key(0x3B) // F1: one player
		run(base + 10*sec)
		tick, mode, tb, quit := e.State()
		if quit || int(tb) != table || mode != ModePlaying {
			t.Fatalf("table %d: tick %d mode %d table %d quit %v", table, tick, mode, tb, quit)
		}
		if want := int(10 * SampleRate * 4); pcm < want-2744 || pcm > want+2744 {
			t.Errorf("table %d: %d PCM bytes for 10 s", table, pcm)
		}
		// 200 lines (doubled to 400 scanlines) in the low resolution
		// option, 350 in the high one
		if f := e.Frame(); f.Rect.Dx() != 320 || (f.Rect.Dy() != 200 && f.Rect.Dy() != 350) {
			t.Errorf("table %d: frame %v", table, f.Rect)
		}
	}
}
