//go:build recomp

package main

import (
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballdreams/internal/install"
)

func init() {
	hostabi.RegisterImport(func(chosen, root string) (string, error) {
		if chosen == "" {
			return imported(root), nil
		}
		if err := os.MkdirAll(root, 0700); err != nil {
			return "", err
		}
		return install.ImportChosen(chosen, root)
	})
}

// imported is the game an earlier import left in root, or "".
func imported(root string) string {
	for _, name := range []string{"Data", "Data-DOS1", "Data-DOS2"} {
		if dir := filepath.Join(root, name); install.Imported(dir) {
			return dir
		}
	}
	return ""
}
