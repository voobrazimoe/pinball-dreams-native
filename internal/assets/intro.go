// Package assets imports data records from supported releases of Dreams.
package assets

import (
	"fmt"
	"os"
	"path/filepath"
)

const IntroPalette = "INTRO.PAL"
const PaletteSize = 256 * 3
const introDigest = "e40c88a80e054efac8852537e450240e1e1e34574c6d64141d22ab27a96d9653"

// IntroColors prefers the imported VGA palettes. Original CD folders can
// also be selected directly, without writing anything into them.
func IntroColors(dir string) ([]byte, error) {
	const size = 4 * PaletteSize
	if path, err := FindFile(dir, IntroPalette); err == nil {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if len(b) != size || digest(b) != introDigest {
			return nil, fmt.Errorf("invalid %s record", IntroPalette)
		}
		return b, nil
	}
	p, err := FindFile(dir, "DDPCINTR.EXE")
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	pal, err := cut(b, []span{{0x970, 0x970 + size}})
	if err != nil || digest(pal) != introDigest {
		return nil, fmt.Errorf("%s does not hold the expected palettes", filepath.Base(p))
	}
	return pal, nil
}
