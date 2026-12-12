package install

import (
	"fmt"
	"os"
	"path/filepath"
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
	if Imported(dst) && Standalone(dst) == SourceID(src) {
		return CheckSource(src)
	}
	return ImportNew(src, dst)
}
