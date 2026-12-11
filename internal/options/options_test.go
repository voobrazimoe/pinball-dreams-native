package options

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"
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

// The music key has three values; the record only tells off from on.
func TestMusicKey(t *testing.T) {
	state := t.TempDir()
	if m := LoadMusic(state); m != music.All {
		t.Fatalf("unset: %v", m)
	}
	for _, m := range []music.Mode{music.Jingles, music.Effects, music.All} {
		if err := SaveMusic(state, "", m); err != nil {
			t.Fatal(err)
		}
		if got := LoadMusic(state); got != m {
			t.Fatalf("saved %v, loaded %v", m, got)
		}
		rec := Load(state, "")
		if want := map[bool]byte{true: 2, false: 1}[m == music.Effects]; rec[1] != want {
			t.Fatalf("%v: record byte %d", m, rec[1])
		}
		if text := Apply(Defaults, map[string]string{MusicKey: m.String()}); text[1] != rec[1] {
			t.Fatalf("%v: Apply gives %d", m, text[1])
		}
	}
	// the options screen's "on" keeps jingles only
	on := append([]byte(nil), Defaults...)
	if got := Text(on, map[string]string{MusicKey: "jingles"}); got[0] != [2]string{MusicKey, "jingles"} {
		t.Fatalf("on with jingles: %v", got[0])
	}
}
