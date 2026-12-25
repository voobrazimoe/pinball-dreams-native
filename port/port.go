//go:build recomp

// Package port is Pinball Dreams for a program that plays more than one game
// of the trilogy: finding and importing the original files, and the running
// game as a hostabi.Core. The single game's apps do not use it. Like them it
// needs the tags recomp,pdnative and the table bindings (docs/recomp.md).
package port

import (
	"image"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/hostabi"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/deluxe"
	"pinballdreams/internal/engine"
	"pinballdreams/internal/install"
	"pinballdreams/internal/tables"
)

// The editions, named as the folders the single game's app imports them to.
const (
	Deluxe = "Data"
	DOS1   = "Data-DOS1" // Pinball Dreams
	DOS2   = "Data-DOS2" // Pinball Dreams II
)

// Found names the edition whose files lie in the last folder of trail, or "".
// Deluxe holds the folders of both programs, so look above before below.
func Found(trail []string) string {
	dir := trail[len(trail)-1]
	if !install.HasSource(dir) {
		return ""
	}
	id := install.SourceID(dir)
	if id == 0 {
		id = install.Standalone(dir) // imported before
	}
	return [...]string{Deluxe, DOS1, DOS2}[id]
}

// Copy imports the edition that Found named into the empty folder stage.
func Copy(trail []string, stage string) error {
	return install.Copy(trail[len(trail)-1], stage)
}

// Check says what keeps an imported folder from being played.
func Check(dir string) error { return install.Validate(dir) }

// Ready is a quick Check, for each start.
func Ready(dir string) bool { return install.Imported(dir) }

// Explain says what a folder without the game lacks.
func Explain(dir string) error { return install.CheckSource(dir) }

var programs = engine.Programs{PD: tables.PD(), PD2: tables.PD2(), Menu: deluxe.Program(), Intro: true}

// Load starts the game in data on host clock ns and keeps what it writes in
// state, where each DOS edition has a folder of its own.
func Load(data, state string, ns int64) (hostabi.Core, error) {
	data, err := filepath.Abs(data)
	if err != nil {
		return nil, err
	}
	return engine.LoadCore(programs, data, state, ns)
}

// Shape is the size, in square pixels, that a frame is shown in.
func Shape(frame image.Point) image.Point { return frame }

// Logo is the title picture of the edition in data, with the places of the
// game's name and of plain ground in it. The picture fills a 4:3 screen.
func Logo(data string) (picture *image.RGBA, logo, ground image.Rectangle, err error) {
	t, err := assets.ReadTitle(data)
	if err != nil {
		return nil, logo, ground, err
	}
	return t.Picture, t.Logo, t.Ground, nil
}

// Suspended tells whether the last program with state was ended by the system
// during a game of the edition, which the next Load then restores.
func Suspended(state, edition string) bool {
	folder := map[string]string{DOS1: "DOS1", DOS2: "DOS2"}[edition]
	_, err := os.Stat(filepath.Join(state, folder, engine.SuspendedName))
	return err == nil
}
