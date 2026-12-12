package install

import (
	"os"
	"path/filepath"

	"pinballdreams/internal/assets"
)

func (e edition) copyDOSIntro(src, dst string) error {
	program := e.program + ".EXE"
	exe := find(src, program)
	imported := find(src, assets.DOSIntroFolder)
	// Older imports may lack the startup files.
	if exe == "" && imported == "" {
		return nil
	}
	source := src
	if exe == "" {
		source = imported
	}
	stage, err := os.MkdirTemp(dst, ".intro-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if exe != "" {
		data, err := assets.DOSIntroRecords(exe, program)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(stage, assets.DOSIntroData), data, 0600); err != nil {
			return err
		}
	} else {
		records := filepath.Join(imported, assets.DOSIntroData)
		if _, _, err := assets.ReadDOSIntro(records, program); err != nil {
			return err
		}
		if err := copyFile(records, filepath.Join(stage, assets.DOSIntroData)); err != nil {
			return err
		}
	}
	files := []string{"INTRO.MOD", "FONT.SPR"}
	for _, slide := range assets.DOSIntroSlides(program) {
		files = append(files, slide.File)
	}
	for _, name := range files {
		path := find(source, name)
		if path == "" && exe != "" {
			return nil
		} // A playable local DOS folder can omit the intro.
		if err := copyFile(path, filepath.Join(stage, name)); err != nil {
			return err
		}
	}
	target := filepath.Join(dst, assets.DOSIntroFolder)
	if err := os.Rename(stage, target); err != nil && !os.IsExist(err) {
		return err
	}
	return nil
}
