package fli

import (
	"os"
	"path/filepath"
	"testing"
)

// Every clip of the game decodes to its last frame.
func TestGameClips(t *testing.T) {
	dir := os.Getenv("PD_GAME_DIR")
	if dir == "" {
		t.Skip("PD_GAME_DIR not set")
	}
	names, _ := filepath.Glob(filepath.Join(dir, "DELUXE", "*.FLI"))
	if len(names) == 0 {
		t.Fatal("no clips")
	}
	for _, n := range names {
		a, err := Open(n)
		if err != nil {
			t.Fatal(n, err)
		}
		frames := 0
		for {
			ok, err := a.Next()
			if err != nil {
				t.Fatal(n, err)
			}
			if !ok {
				break
			}
			frames++
		}
		if frames != a.Frames {
			t.Fatalf("%s: %d of %d frames", n, frames, a.Frames)
		}
	}
}
