//go:build recomp && pdnative

package engine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/gamedata"
	"pinballdreams/internal/install"
)

// TestStandaloneWithAmigaMusic runs the full standalone regression with
// Amiga music on a temporary DOS installation. The DOS records still
// provide the table rules and physics.
func TestStandaloneWithAmigaMusic(t *testing.T) {
	source := os.Getenv("PD_DOS1_DIR")
	if source == "" {
		t.Skip("PD_DOS1_DIR not set")
	}
	for _, format := range []string{"ADF", "IPF"} {
		t.Run(format, func(t *testing.T) {
			first := os.Getenv("PD_" + format + "1")
			second := os.Getenv("PD_" + format + "2")
			if first == "" && second == "" {
				t.Skipf("PD_%s1 and PD_%s2 not set", format, format)
			}
			if first == "" || second == "" {
				t.Fatalf("PD_%s1 and PD_%s2 must be set together", format, format)
			}
			t.Setenv("PD_MENU", "")
			root := t.TempDir()
			media, tests := filepath.Join(root, "AmigaMedia"), filepath.Join(root, "Data")
			if err := install.ImportAmigaMedia(first, second, media); err != nil {
				t.Fatal(err)
			}
			verifyAmigaFlipperFrames(t, media)
			if err := install.ImportNew(source, tests); err != nil {
				t.Fatal(err)
			}
			modules := make(map[string]*modplayer.Module, 6)
			for _, role := range []string{"INTRO", "SELECT", "LEVEL1", "LEVEL2", "LEVEL3", "LEVEL4"} {
				name := role + ".MOD"
				data, err := os.ReadFile(filepath.Join(media, "music", name))
				if err != nil {
					t.Fatal(err)
				}
				modules[role], err = modplayer.Decode(data)
				if err != nil {
					t.Fatal(err)
				}
				dst := filepath.Join(tests, "DREAMS1")
				if role == "INTRO" {
					dst = filepath.Join(dst, assets.DOSIntroFolder)
				}
				path, err := assets.FindFile(dst, name)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			loaded := make(map[string]bool, len(modules))
			testDOSSession(t, tests, filepath.Join(root, "State"), 1, func(role string, got *modplayer.Module) {
				if !reflect.DeepEqual(got, modules[role]) {
					t.Fatalf("%s did not load the Amiga module", role)
				}
				loaded[role] = true
			})
			if len(loaded) != len(modules) {
				t.Fatalf("loaded %d of %d Amiga modules", len(loaded), len(modules))
			}
		})
	}
}

func verifyAmigaFlipperFrames(t *testing.T, root string) {
	t.Helper()
	for number, name := range gamedata.AmigaTableNames {
		table, err := gamedata.LoadAmigaTable(root, number)
		if err != nil {
			t.Fatal(err)
		}
		for side := range table.Records.Flippers {
			var previous []byte
			for pose := range gamedata.AmigaFlipperPoses {
				mask, err := table.FlipperMask(side, pose)
				if err != nil {
					t.Fatal(err)
				}
				at := fmt.Sprintf("%s flipper %d pose %d", name, side, pose)
				if bytes.IndexByte(mask.Pix, 255) < 0 {
					t.Errorf("%s is empty", at)
				}
				if bytes.Equal(mask.Pix, previous) {
					t.Errorf("%s repeats the previous mask", at)
				}
				previous = mask.Pix
			}
		}
	}
}
