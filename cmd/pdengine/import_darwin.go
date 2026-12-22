//go:build recomp && cgo

package main

import "C"

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"

	"pinballdreams/internal/install"
	"pinballdreams/internal/options"
)

// pd_import imports chosen below root. It returns an error message, or NULL
// and the import's folder in imported; the caller frees both.
//
//export pd_import
func pd_import(chosen, root *C.char, imported **C.char) *C.char {
	dir, err := install.ImportChosen(C.GoString(chosen), C.GoString(root))
	if err != nil {
		return C.CString(err.Error())
	}
	*imported = C.CString(dir)
	return nil
}

//export pd_game_ready
func pd_game_ready(dir *C.char) C.int {
	if install.Imported(C.GoString(dir)) {
		return 1
	}
	return 0
}

// pd_launcher_prepare readies a start from RecompLauncher as on Windows and
// Linux: the game in source is imported below state once, and settings.ini
// wins over the game's options record. Returns like pd_import.
//
//export pd_launcher_prepare
func pd_launcher_prepare(source, state *C.char, data **C.char) *C.char {
	dir, err := launcherGame(C.GoString(source), C.GoString(state))
	if err != nil {
		return C.CString(err.Error())
	}
	if err := options.FromLauncher(C.GoString(state), filepath.Join(dir, "DELUXE")); err != nil {
		fmt.Fprintln(os.Stderr, "Could not apply settings.ini:", err)
	}
	*data = C.CString(dir)
	return nil
}

func launcherGame(source, state string) (string, error) {
	if err := os.MkdirAll(state, 0700); err != nil {
		return "", err
	}
	if source == "" {
		for _, name := range []string{"Data", "Data-DOS1", "Data-DOS2"} {
			if dir := filepath.Join(state, name); install.Imported(dir) {
				return dir, nil
			}
		}
		return "", errors.New("choose your Pinball Dreams folder in RecompLauncher")
	}
	if install.Complete(source) {
		return source, nil
	}
	return install.ImportChosen(source, state)
}

// pd_launcher_fullscreen is 1 or 0 from settings.ini, or -1 on an error.
//
//export pd_launcher_fullscreen
func pd_launcher_fullscreen(state *C.char) C.int {
	on, err := settings.LoadLauncherFullscreen(C.GoString(state))
	switch {
	case err != nil:
		return -1
	case on:
		return 1
	}
	return 0
}

//export pd_launcher_save_fullscreen
func pd_launcher_save_fullscreen(state *C.char, on C.int) C.int {
	if settings.SaveLauncherFullscreen(C.GoString(state), on != 0) != nil {
		return 0
	}
	return 1
}
