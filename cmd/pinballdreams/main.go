//go:build recomp && (linux || windows)

// Command pinballdreams is the Windows and Linux app: the shared trilogy
// desktop host (window, presenter, sound, keyboard, mouse, gamepads) around
// the Dreams engine. Build with recomp,pdnative (see docs/recomp.md).
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/desktop"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/launch"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/settings"
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/storage"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/deluxe"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/install"
	"pinballdreams/internal/options"
	"pinballdreams/internal/x86"
)

var programs = engine.Programs{
	PD:    dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup},
	PD2:   dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup},
	Menu:  deluxe.Program(),
	Intro: true,
}

// app names Dreams' folder in the user's configuration folder.
var app = storage.App{Folder: "pinballdreams", WindowsFolder: "PinballDreams"}

// importDialog is the first start without the game, as in Fantasies:
// import the original files from a DOS, CD or GOG installation into the app's storage, or quit. There is no bundled demo.
var importDialog = launch.Game{
	Title: "Pinball Dreams",
	Text: "Pinball Dreams needs the original files.\n\n" +
		"Choose an unpacked DOS folder with PD.EXE or PD2.EXE,\n" +
		"a GOG installation with game.gog or a Deluxe CD folder.\n" +
		"The originals stay unchanged.",
	PickTitle: "Choose the Pinball Dreams folder",
	Copy:      install.Copy,
	Validate:  install.CheckSource,
}

// gameDir finds the game, in Fantasies' order: an explicit folder (as
// RecompLauncher passes it), the game beside the executable (also in a
// "game" folder there), the import in storage, else the import dialog.
func gameDir(explicit, storageDir string) (string, error) {
	if explicit != "" {
		dir, err := filepath.Abs(explicit)
		if err != nil {
			return "", err
		}
		if install.Complete(dir) {
			return dir, nil
		}
		// Keep each episode separate even if Deluxe is already installed.
		imported := filepath.Join(storageDir, "Data")
		if id := install.SourceID(dir); id != 0 {
			imported += fmt.Sprintf("-DOS%d", id)
		}
		if err := install.EnsureImport(dir, imported); err != nil {
			return "", fmt.Errorf("%s: %w", explicit, err)
		}
		return imported, nil
	}
	if root, err := storage.PortableRoot(); err == nil {
		for _, dir := range []string{root, filepath.Join(root, "game")} {
			if install.Complete(dir) {
				return dir, nil
			}
		}
	}
	imported := filepath.Join(storageDir, "Data")
	if install.Complete(imported) {
		return imported, nil
	}
	dir, _, err := launch.Choose(importDialog, imported)
	return dir, err
}

func run() error {
	dataFlag := flag.String("data-dir", "", "unpacked DOS, Deluxe CD, GOG or imported game folder")
	game := flag.String("game", "", "same as -data-dir")
	configDir := flag.String("config-dir", "", "folder for settings, high scores and the imported game (default: userdata beside the program)")
	duration := flag.Duration("duration", 0, "close after this long (smoke tests)")
	flag.Parse()
	if *dataFlag == "" {
		*dataFlag = *game
	}
	dir, err := app.StateDirectory(*configDir)
	if err != nil {
		return err
	}
	data, err := gameDir(*dataFlag, dir)
	if errors.Is(err, launch.ErrQuit) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := storage.CheckSeparate(data, dir); err != nil {
		return err
	}
	if storage.Launched() {
		// the launcher's settings.ini wins over the game's options record
		seed := filepath.Join(data, "DELUXE")
		if err := options.FromLauncher(dir, seed); err != nil {
			fmt.Fprintln(os.Stderr, "Could not apply settings.ini:", err)
		}
	}
	desktop.Title = "Pinball Dreams"
	desktop.TabKey = 0x0F // Tab: next table
	start := time.Now()
	clock := func() int64 { return int64(time.Since(start)) }
	core, err := engine.LoadCore(programs, data, dir, clock())
	if err != nil {
		return err
	}
	o := desktop.Options{Clock: clock, Duration: *duration}
	o.LoadFullscreen = func() (bool, error) {
		if storage.Launched() {
			return settings.LoadLauncherFullscreen(dir)
		}
		return settings.LoadFullscreen(dir)
	}
	o.SaveFullscreen = func(on bool) error {
		if storage.Launched() {
			return settings.SaveLauncherFullscreen(dir, on)
		}
		return settings.SaveFullscreen(dir, on)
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
