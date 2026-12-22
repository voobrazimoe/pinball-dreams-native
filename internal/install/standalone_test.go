package install

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRejectUnknownDOSRevision(t *testing.T) {
	for i, name := range []string{"pd.exe", "Pd2.Exe"} {
		src, dst := t.TempDir(), filepath.Join(t.TempDir(), "Data")
		if err := os.WriteFile(filepath.Join(src, name), []byte("MZ"), 0600); err != nil {
			t.Fatal(err)
		}
		if SourceID(src) != i+1 {
			t.Fatal("missed", name)
		}
		if err := EnsureImport(src, dst); err == nil {
			t.Fatal("accepted", name)
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatal("left import behind", err)
		}
	}
}

// The code around the game data may differ: loaders, cracks, other builds.
func TestDOSProgramMayDiffer(t *testing.T) {
	for id, key := range map[int]string{1: "PD_DOS1_DIR", 2: "PD_DOS2_DIR"} {
		source := os.Getenv(key)
		if source == "" {
			t.Log(key + " not set")
			continue
		}
		dir := t.TempDir()
		if err := copyTree(source, dir); err != nil {
			t.Fatal(err)
		}
		e := editions[id-1]
		exe := filepath.Join(dir, e.program+".EXE")
		b, err := os.ReadFile(exe)
		if err != nil {
			t.Fatal(err)
		}
		at := 16*int(b[8]) + 16*256*int(b[9]) + 0x100
		b[at] ^= 0xff // code
		os.WriteFile(exe, append(b, "appended"...), 0600)
		if err := CheckSource(dir); err != nil {
			t.Errorf("DOS%d with other code: %v", id, err)
		}
		if err := os.WriteFile(exe, bytes.Repeat(b[:64], 16), 0600); err != nil {
			t.Fatal(err)
		}
		if CheckSource(dir) == nil {
			t.Errorf("DOS%d without its data passed", id)
		}
	}
}

// PD_GOG_SOURCE is a GOG installer of Dreams Deluxe, or a folder with one.
func TestImportChosen(t *testing.T) {
	for name, key := range map[string]string{"Data": "PD_GOG_SOURCE", "Data-DOS1": "PD_DOS1_DIR", "Data-DOS2": "PD_DOS2_DIR"} {
		t.Run(name, func(t *testing.T) {
			source := os.Getenv(key)
			if source == "" {
				t.Skip(key + " not set")
			}
			if name != "Data" {
				source = filepath.Dir(source) // the folder above
			}
			root := t.TempDir()
			dir, err := ImportChosen(source, root)
			if err != nil {
				t.Fatal(err)
			}
			if dir != filepath.Join(root, name) || !Imported(dir) {
				t.Fatal("imported", dir)
			}
			if name == "Data" {
				for _, f := range []string{"MUSIC/TRACK02.OGG", "DELUXE/DDPCOPTN.BIN", "HISTORY"} {
					if path(dir, f) == "" {
						t.Errorf("%s is missing", f)
					}
				}
			}
			mark := filepath.Join(dir, "mark")
			os.WriteFile(mark, nil, 0600)
			if again, err := ImportChosen(source, root); err != nil || again != dir {
				t.Fatal(again, err)
			}
			if _, err := os.Stat(mark); err != nil {
				t.Error("the import was replaced")
			}
			if left, _ := filepath.Glob(filepath.Join(root, ".*")); len(left) != 0 {
				t.Errorf("left %v", left)
			}
		})
	}
}
