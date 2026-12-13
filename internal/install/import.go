package install

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"pinballdreams/internal/assets"
)

// ImportNew builds a sibling staging tree so incomplete data never becomes
// the game directory. Existing folders (including saves) are left alone.
func ImportNew(src, dst string) error {
	if err := CheckSource(src); err != nil {
		return err
	}
	return importToNew(dst, func(stage string) error { return Copy(src, stage) })
}

func importToNew(dst string, fill func(string) error) error {
	if _, err := os.Lstat(dst); err == nil {
		return fmt.Errorf("%s already exists", dst)
	} else if !os.IsNotExist(err) {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(dst), ".pdimport-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := fill(stage); err != nil {
		return err
	}
	return os.Rename(stage, dst)
}

// EnsureImport reuses an existing local import only for the same edition.
// Never replace a different game or ignore an invalid folder selection.
func EnsureImport(src, dst string) error {
	id := SourceID(src)
	existing := Standalone(dst)
	if existing == id && (id != 0 || Imported(dst)) {
		if err := CheckSource(src); err != nil {
			return err
		}
		if id != 0 {
			e := editions[id-1]
			folder := find(dst, e.folder)
			if err := e.validate(folder); err != nil {
				return err
			}
			if find(folder, assets.DOSIntroFolder) == "" {
				if err := e.copyDOSIntro(src, folder); err != nil {
					return err
				}
			}
			return e.updateFlipperData(src, folder)
		}
		return nil
	}
	return ImportNew(src, dst)
}

// updateFlipperData replaces only a known older record. Extract the
// missing data from the same supported local executable.
func (e edition) updateFlipperData(source, folder string) error {
	path := find(folder, e.program+".PDA")
	if _, err := assets.Read(path); !errors.Is(err, assets.ErrLegacyStandalone) {
		return err
	}
	name := e.program + ".EXE"
	data, err := assets.StandaloneRecords(find(source, name), name)
	if err != nil {
		return err
	}
	temp, err := os.CreateTemp(folder, ".pdarecord-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	_, writeErr := temp.Write(data)
	closeErr := temp.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(temp.Name(), path)
}
