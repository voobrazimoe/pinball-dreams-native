// Package install finds and imports standalone DOS releases and Deluxe
// files: an unpacked CD (DELUXE, DREAMS1, DREAMS2, HISTORY) or a GOG
// installation, whose CD is the image game.gog. Import copies the folders
// the port reads into the app's storage; the source is never changed.
package install

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"pinballdreams/internal/assets"
	"strings"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/original"
)

// Folders the port reads, from the root of the CD.
var Folders = []string{"DELUXE", "DREAMS1", "DREAMS2", "HISTORY"}

// required are the files without which the game does not start.
var required = []string{"DELUXE/DDPCMAIN.EXE", "DREAMS1/PD.EXE", "DREAMS2/PD2.EXE"}

// Music is the GOG installation's folder of CD audio tracks.
const Music = "MUSIC"

// Seeds are the files the game writes; a GOG installation keeps them in its
// own DELUXE folder (drive C: of its DOSBox), which wins over the CD's.
var Seeds = []string{"HISCORES.PD1", "HISCORES.PD2", "DDPCOPTN.BIN"}

// find is name in dir, compared without case, or "".
func find(dir, name string) string {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	for _, e := range ents {
		if strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// path resolves a slash path under root without case.
func path(root, rel string) string {
	cur := root
	for _, p := range strings.Split(rel, "/") {
		if cur = find(cur, p); cur == "" {
			return ""
		}
	}
	return cur
}

// Complete reports whether dir holds the game as the port reads it.
func Complete(dir string) bool { return Validate(dir) == nil }

// Validate accepts an unpacked game folder.
func Validate(dir string) error {
	if id := Standalone(dir); id != 0 {
		e := editions[id-1]
		folder := find(dir, e.folder)
		if _, err := assets.Read(find(folder, e.program+".PDA")); err != nil {
			return err
		}
		return e.validate(folder)
	}
	for _, r := range required {
		if path(dir, r) == "" && path(dir, strings.TrimSuffix(r, ".EXE")+".PDA") == "" {
			return fmt.Errorf("%s is missing: choose the unpacked DOS folder (PD.EXE or PD2.EXE), the Pinball Dreams Deluxe folder (with DELUXE, DREAMS1 and DREAMS2) or the GOG installation (with game.gog)", strings.ReplaceAll(r, "/", string(filepath.Separator)))
		}
	}
	return nil
}

// Image is the CD image of a GOG installation in dir, or "".
func Image(dir string) string {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		n := strings.ToLower(e.Name())
		if !e.IsDir() && (strings.HasSuffix(n, ".gog") || strings.HasSuffix(n, ".iso")) {
			return filepath.Join(dir, e.Name())
		}
	}
	return ""
}

// CheckSource accepts what Copy can import: a game folder or a GOG
// installation.
func CheckSource(dir string) error {
	if e, ok := sourceEdition(dir); ok {
		name := e.program + ".EXE"
		if _, err := assets.StandaloneRecords(find(dir, name), name); err != nil {
			return err
		}
		return e.validate(dir)
	}
	if Validate(dir) == nil {
		return nil
	}
	if img := Image(dir); img != "" {
		iso, err := original.OpenImage(img)
		if err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(img), err)
		}
		defer iso.Close()
		for _, r := range required {
			if !iso.Has(r) {
				return fmt.Errorf("%s holds no Pinball Dreams Deluxe (%s missing)", filepath.Base(img), r)
			}
		}
		return nil
	}
	return Validate(dir)
}

// HasSource tells whether Copy can import dir.
func HasSource(dir string) bool { return CheckSource(dir) == nil }

// Find returns the folder to import from what the player chose: the game's
// folder or one above it, a CD image, a GOG installation or a GOG
// installer. Packed files go to a new folder below temp, which cleanup
// removes.
func Find(chosen, temp string) (dir string, cleanup func(), err error) {
	dir, cleanup, err = original.Find(chosen, temp, HasSource)
	if errors.Is(err, original.ErrNotFound) {
		if e := CheckSource(chosen); e != nil {
			err = e // says what is missing
		}
	}
	return dir, cleanup, err
}

// Copy copies Folders from source (a game folder or a GOG installation)
// into stage, then the GOG installation's own saves over the CD's.
func Copy(source, stage string) error {
	// Source and destination must be disjoint. A staging folder inside
	// DREAMS1, for instance, would be copied recursively into itself.
	from, err := filepath.EvalSymlinks(source)
	if err != nil {
		return err
	}
	to, err := filepath.EvalSymlinks(stage)
	if err != nil {
		return err
	}
	from, err = filepath.Abs(from)
	if err != nil {
		return err
	}
	to, err = filepath.Abs(to)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(from, to); err == nil && (rel == "." || filepath.IsLocal(rel)) {
		return errors.New("choose a new destination outside the source folder")
	}
	entries, err := os.ReadDir(stage)
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return errors.New("the import staging directory must be empty")
	}
	if e, ok := sourceEdition(source); ok {
		return e.importDOS(source, stage)
	}
	if id := Standalone(source); id != 0 {
		e := editions[id-1]
		dir := find(source, e.folder)
		if err := Validate(source); err != nil {
			return err
		}
		for _, n := range append(e.files(), e.program+".PDA", Seeds[id-1]) {
			if p := find(dir, n); p != "" {
				if err := copyFile(p, filepath.Join(stage, e.folder, n)); err != nil {
					return err
				}
			}
		}
		return e.copyDOSIntro(dir, filepath.Join(stage, e.folder))
	}
	if err := stageFiles(source, stage); err != nil {
		return err
	}
	for _, r := range required {
		dir, name := filepath.Split(filepath.FromSlash(r))
		if err := assets.Import(filepath.Join(stage, dir), name); err != nil {
			return err
		}
	}
	dir := filepath.Join(stage, "DELUXE")
	if find(dir, "DDPCINTR.EXE") != "" || find(dir, assets.IntroPalette) != "" {
		pal, err := assets.IntroColors(dir)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, assets.IntroPalette), pal, 0600); err != nil {
			return err
		}
	}
	// Only prune the private staging tree, never the source.
	for _, folder := range append([]string{Music}, Folders...) {
		root := filepath.Join(stage, folder)
		if _, err := os.Stat(root); os.IsNotExist(err) {
			continue
		}
		if err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".EXE") {
				return os.Remove(p)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func stageFiles(source, stage string) error {
	if Validate(source) == nil {
		for _, f := range Folders {
			if src := path(source, f); src != "" {
				if err := copyTree(src, filepath.Join(stage, f)); err != nil {
					return err
				}
			}
		}
	} else if img := Image(source); img != "" {
		iso, err := original.OpenImage(img)
		if err != nil {
			return err
		}
		defer iso.Close()
		for _, f := range Folders {
			if err := iso.Extract(f, filepath.Join(stage, f)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
	} else {
		return Validate(source)
	}
	// GOG's CD audio tracks (MUSIC/TrackNN.ogg, beside game.gog): the
	// intro's music
	if d := path(source, Music); d != "" {
		if err := copyTree(d, filepath.Join(stage, Music)); err != nil {
			return err
		}
	}
	if d := path(source, "DELUXE"); d != "" {
		for _, n := range Seeds {
			if src := find(d, n); src != "" {
				if err := copyFile(src, filepath.Join(stage, "DELUXE", n)); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, strings.ToUpper(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		return copyFile(p, target)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0700); err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
