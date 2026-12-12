package install

import (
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
	if err := Copy(src, stage); err != nil {
		return err
	}
	return os.Rename(stage, dst)
}

// EnsureImport reuses an existing local import only for the same edition.
// Never replace a different game or ignore an invalid folder selection.
func EnsureImport(src, dst string) error {
	id := SourceID(src)
	if Imported(dst) && Standalone(dst) == id {
		if err := CheckSource(src); err != nil {
			return err
		}
		if id != 0 {
			e := editions[id-1]
			folder := find(dst, e.folder)
			if find(folder, assets.DOSIntroFolder) == "" {
				return e.copyDOSIntro(src, folder)
			}
		}
		return nil
	}
	return ImportNew(src, dst)
}
