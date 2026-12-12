package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"pinballdreams/internal/assets"
)

type edition struct {
	id                        int
	folder, program, selector string
	extensions                [4]string
}

var editions = []edition{
	{1, "DREAMS1", "PD", "PDTIT.VGA", [4]string{"IGN", "STW", "BBX", "NTM"}},
	{2, "DREAMS2", "PD2", "SELECT.VGA", [4]string{"UND", "SFR", "MNG", "STT"}},
}

// Only the files the native player consumes are copied. The DOS versions
// include unrelated launchers, installers and sound drivers.
func (e edition) files() []string {
	files := []string{e.selector, "HIGHSCOR.VGA", "FLIPPERS.SPR", "SELECT.MOD"}
	for i, ext := range e.extensions {
		files = append(files, fmt.Sprintf("LEVEL%d.MOD", i+1), "TABLE2M."+ext, "TBLDETLO."+ext)
		if ext != "IGN" {
			files = append(files, "TBLDETHI."+ext)
		}
	}
	return files
}

func (e edition) validate(dir string) error {
	for _, name := range e.files() {
		path := find(dir, name)
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("missing DOS resource %s", name)
		}
		if (filepath.Ext(name) == ".VGA" && info.Size() != 320*200) ||
			(strings.HasPrefix(name, "TABLE2M.") && info.Size() != 320*512) ||
			(strings.HasPrefix(name, "TBLDET") && info.Size() > 0x3e80) {
			return fmt.Errorf("invalid size for DOS resource %s", name)
		}
	}
	return nil
}

// Standalone returns the installed DOS edition number, or zero for Deluxe.
func Standalone(dir string) int {
	if find(dir, "DELUXE") != "" {
		return 0
	}
	for _, e := range editions {
		root := find(dir, e.folder)
		if root == "" {
			continue
		}
		if path := find(root, e.program+".PDA"); path != "" {
			if img, err := assets.Read(path); (err == nil && img.Selector != nil) || errors.Is(err, assets.ErrLegacyStandalone) {
				return e.id
			}
		}
	}
	return 0
}

func sourceEdition(dir string) (edition, bool) {
	if find(dir, "DELUXE") != "" {
		return edition{}, false
	}
	for _, e := range editions {
		if find(dir, e.program+".EXE") != "" {
			return e, true
		}
	}
	return edition{}, false
}

func (e edition) importDOS(src, stage string) error {
	if err := e.validate(src); err != nil {
		return err
	}
	name := e.program + ".EXE"
	b, err := assets.StandaloneRecords(find(src, name), name)
	if err != nil {
		return err
	}
	dir := filepath.Join(stage, e.folder)
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, e.program+".PDA"), b, 0600); err != nil {
		return err
	}
	for _, n := range e.files() {
		if err = copyFile(find(src, n), filepath.Join(dir, n)); err != nil {
			return err
		}
	}
	if err := e.copyDOSIntro(src, dir); err != nil {
		return err
	}
	// Dreams II may append four bytes to the 16 nine-byte records.
	if p := find(src, "HISCORES"); p != "" {
		scores, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if len(scores) == 144 || len(scores) == 148 {
			return os.WriteFile(filepath.Join(dir, Seeds[e.id-1]), scores[:144], 0600)
		}
	}
	return nil
}

// SourceID identifies an unpacked DOS source before import. CheckSource
// must still validate the revision and the resource set.
func SourceID(dir string) int {
	e, _ := sourceEdition(dir)
	return e.id
}

// Imported reports whether a folder can run without any DOS executables.
func Imported(dir string) bool {
	if Standalone(dir) != 0 {
		return Complete(dir)
	}
	for _, r := range required {
		if path(dir, strings.TrimSuffix(r, ".EXE")+".PDA") == "" {
			return false
		}
	}
	return true
}
