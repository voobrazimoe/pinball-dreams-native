package install

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

// ImportAmigaAudio writes the individual signed 8-bit sample banks into a
// new directory. This export is separate from a playable game import.
func ImportAmigaAudio(first, second, dst string) error {
	a, err := readDreamsDisk(first)
	if err != nil {
		return err
	}
	b, err := readDreamsDisk(second)
	if err != nil {
		return err
	}
	banks, err := media.ReadDreamsBanks(a, b)
	if err != nil {
		return err
	}
	return importToNew(dst, func(stage string) error {
		for role, pcm := range banks {
			if err := os.WriteFile(filepath.Join(stage, role+".pcm"), pcm, 0600); err != nil {
				return err
			}
		}
		return nil
	})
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
