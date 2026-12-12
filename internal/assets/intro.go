// Package assets imports data records from supported releases of Dreams.
package assets

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"

	"pinballdreams/internal/gamedata"
)

const IntroPalette = "INTRO.PAL"
const PaletteSize = 256 * 3

// IntroColors prefers the imported VGA palettes. Original CD folders can
// also be selected directly, without writing anything into them.
func IntroColors(dir string) ([]byte, error) {
	const size = 4 * PaletteSize
	if path, err := gamedata.FindFile(dir, IntroPalette); err == nil {
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		if len(b) != size || digest(b) != "e40c88a80e054efac8852537e450240e1e1e34574c6d64141d22ab27a96d9653" {
			return nil, fmt.Errorf("invalid %s record", IntroPalette)
		}
		return b, nil
	}
	p, err := gamedata.FindFile(dir, "DDPCINTR.EXE")
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	if digest(b) != "06323519692dc8930a8f8e468af8c3c1740f982a91089be38a098a584dae12fd" {
		return nil, fmt.Errorf("unsupported %s revision", filepath.Base(p))
	}
	offset := int(binary.LittleEndian.Uint16(b[8:]))*16 + 0x970
	return b[offset : offset+size], nil
}
