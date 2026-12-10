package options

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
)

func TestLauncherRoundTrip(t *testing.T) {
	state := t.TempDir()
	os.WriteFile(filepath.Join(state, settings.TextName), []byte("balls=5\nangle=high\nresolution=high\nfullscreen=on\n"), 0600)
	if err := FromLauncher(state, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(state, Name))
	if b[0] != 2 || b[3] != 2 || b[12] != 2 || b[1] != 1 {
		t.Fatalf("record % x", b)
	}
	b[1] = 2 // the options screen turned the music off
	os.WriteFile(filepath.Join(state, Name), b, 0600)
	if err := ToLauncher(state); err != nil {
		t.Fatal(err)
	}
	keys, _ := settings.ReadText(state)
	if keys["music"] != "off" || keys["balls"] != "5" || keys["fullscreen"] != "on" {
		t.Fatalf("settings.ini %v", keys)
	}
	if err := SaveCRT(state, 2); err != nil || LoadCRT(state) != 2 {
		t.Fatal("crt", err)
	}
}
