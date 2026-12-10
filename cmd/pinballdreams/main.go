//go:build recomp && (linux || windows)

// Command pinballdreams is the Windows and Linux app: the shared trilogy
// desktop host (window, presenter, sound, keyboard, mouse, gamepads) around
// the Dreams engine. Like pdengine it runs the translated game (build tag
// recomp, see docs/recomp.md) and stays private.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/desktop"

	"pinballdreams/build/gen/menu"
	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/x86"
)

var programs = engine.Programs{
	PD:   dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
	PD2:  dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	Menu: dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment},
}

// gameDir is the folder holding DREAMS1 and DREAMS2: the -game flag, else
// "game" beside the executable, else "game" in the working directory.
func gameDir(flagValue string) (string, error) {
	var tries []string
	if flagValue != "" {
		tries = append(tries, flagValue)
	} else {
		if exe, err := os.Executable(); err == nil {
			tries = append(tries, filepath.Join(filepath.Dir(exe), "game"))
		}
		tries = append(tries, "game")
	}
	for _, dir := range tries {
		if _, err := os.Stat(filepath.Join(dir, "DREAMS1")); err == nil {
			return filepath.Abs(dir)
		}
	}
	return "", fmt.Errorf("no Pinball Dreams Deluxe folder (with DREAMS1 and DREAMS2) at %v; pass -game", tries)
}

func stateDir(flagValue string) (string, error) {
	if flagValue != "" {
		return flagValue, os.MkdirAll(flagValue, 0o700)
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "pinball-dreams")
	return dir, os.MkdirAll(dir, 0o700)
}

func run() error {
	game := flag.String("game", "", "Pinball Dreams Deluxe folder (holds DREAMS1 and DREAMS2)")
	state := flag.String("state", "", "folder for the last table and the fullscreen setting")
	duration := flag.Duration("duration", 0, "close after this long (smoke tests)")
	flag.Parse()
	data, err := gameDir(*game)
	if err != nil {
		return err
	}
	dir, err := stateDir(*state)
	if err != nil {
		return err
	}
	desktop.Title = "Pinball Dreams"
	desktop.TabKey = 0x0F // Tab: next table
	// The art has square pixels; the 400-line low resolution mode doubles 200
	// lines (as hosts/macos/game.h).
	start := time.Now()
	clock := func() int64 { return int64(time.Since(start)) }
	core, err := engine.LoadCore(programs, data, dir, clock())
	if err != nil {
		return err
	}
	o := desktop.Options{Clock: clock, Duration: *duration}
	fullscreen := filepath.Join(dir, "fullscreen.cfg")
	o.LoadFullscreen = func() (bool, error) {
		b, err := os.ReadFile(fullscreen)
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return string(b) == "1\n", err
	}
	o.SaveFullscreen = func(on bool) error {
		v := "0\n"
		if on {
			v = "1\n"
		}
		return os.WriteFile(fullscreen, []byte(v), 0o600)
	}
	if a, err := desktop.OpenAudio(); err != nil {
		fmt.Fprintln(os.Stderr, "Audio output unavailable:", err)
	} else {
		defer a.Close()
		o.Audio = a
	}
	return desktop.Run(core, core.Frame(), o)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
