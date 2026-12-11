//go:build recomp

package engine

import "testing"

func TestEngineRunsEveryTable(t *testing.T) {
	dir := gameDir(t)
	progs := tablePrograms()
	e, err := Load(progs, dir, 0, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer e.Destroy()
	var pcm int
	clock := testClock{now: epoch, step: func(now int64) {
		e.Advance(now, func(p []byte) { pcm += len(p) })
	}}
	for table := 0; table < TableCount; table++ {
		if table > 0 {
			e.Key(0x0F) // Tab: next table
		}
		pcm = 0
		clock.run(2 * sec)
		e.Key(0x3B) // F1: one player
		clock.run(8 * sec)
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
