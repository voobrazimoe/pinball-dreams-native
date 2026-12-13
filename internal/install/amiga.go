package install

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

var amigaTableNames = [...]string{"Ignition", "SteelWheel", "BeatBox", "Nightmare"}

// ImportAmigaPlayfields exports the original static playfields as indexed
// PNGs from a local Disk 2. The input image is read only.
func ImportAmigaPlayfields(disk2, dst string) error {
	disk, err := readDreamsDisk(disk2)
	if err != nil {
		return err
	}
	playfields, err := media.ReadDreamsPlayfields(disk)
	if err != nil {
		return err
	}
	return importToNew(dst, func(stage string) error {
		for i, playfield := range playfields {
			if err := writeAmigaPNG(filepath.Join(stage, amigaTableNames[i]+".png"), playfield); err != nil {
				return err
			}
		}
		return nil
	})
}

// ImportAmigaAudio writes the individual signed 8-bit sample banks into a
// new directory. This export is separate from a playable game import.
func ImportAmigaAudio(first, second, dst string) error {
	return importAmigaSound(first, second, dst, false)
}

// ImportAmigaMusic exports the complete Amiga soundtrack as standard
// four-channel MOD files. Each module is assembled from the local images.
func ImportAmigaMusic(first, second, dst string) error {
	return importAmigaSound(first, second, dst, true)
}

func importAmigaSound(first, second, dst string, modules bool) error {
	a, b, err := readDreamsDisks(first, second)
	if err != nil {
		return err
	}
	var files map[string][]byte
	ext := ".pcm"
	if modules {
		files, err = media.ReadDreamsModules(a, b)
		ext = ".MOD"
	} else {
		files, err = media.ReadDreamsBanks(a, b)
	}
	if err != nil {
		return err
	}
	return importToNew(dst, func(stage string) error {
		for role, data := range files {
			if err := os.WriteFile(filepath.Join(stage, role+ext), data, 0600); err != nil {
				return err
			}
		}
		return nil
	})
}

func readDreamsDisks(first, second string) ([]byte, []byte, error) {
	a, err := readDreamsDisk(first)
	if err != nil {
		return nil, nil, err
	}
	b, err := readDreamsDisk(second)
	if err != nil {
		return nil, nil, err
	}
	return a, b, nil
}

func readDreamsDisk(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	// Both verified disk formats fit in 1 MiB. Bound the read before
	// checking the edition's cryptographic fingerprint.
	const maxBytes = 1 << 20
	disk, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(disk) > maxBytes {
		return nil, fmt.Errorf("%s exceeds Dreams disk size", filepath.Base(path))
	}
	return disk, nil
}
