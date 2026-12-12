package assets

import (
	"encoding/binary"
	"fmt"
	"os"
)

// DOSIntroFolder is optional in imports made before startup playback was
// supported. The slides and MOD remain in the original file formats.
const DOSIntroFolder = "INTRO"
const DOSIntroData = "STARTUP.PDA"

type DOSSlide struct {
	File       string
	HoldFrames int
}

type dosIntroLayout struct {
	slides         []DOSSlide
	paletteOffsets []int
	paletteSize    int
	credits        span
	packed         string
}

var dosIntros = map[string]dosIntroLayout{
	"PD.EXE": {
		slides:         []DOSSlide{{"COMPANY.VGA", 70}, {"SPIDER.VGA", 70}, {"PRESENTS.VGA", 5}, {"DIGITAL.VGA", 70}, {"PINBALL.VGA", 90}},
		paletteOffsets: []int{0x1b290, 0x1b350, 0x1b650, 0x1b950, 0x1ba10},
		paletteSize:    64 * 3,
		credits:        span{0x12693, 0x12810},
		packed:         "2ca6608431e1510df75449dcf6c4a90e170d75b20a281d8c61f5160e819cd189",
	},
	"PD2.EXE": {
		slides:         []DOSSlide{{"21STLOGO.VGA", 210}, {"SPIDER.VGA", 210}, {"PRESENTS.VGA", 140}, {"TITLE.VGA", 210}},
		paletteOffsets: []int{0x13590, 0x13890, 0x13b90, 0x13e90},
		paletteSize:    PaletteSize,
		credits:        span{0x1188b, 0x11a58},
		packed:         "a164cedc6e63e48a64bee5c6b01886e0fca0d49fdef38ff4f78fe2de54d55236",
	},
}

func DOSIntroSlides(program string) []DOSSlide { return dosIntros[program].slides }

func ReadDOSIntro(path, program string) (palettes [][]byte, credits []byte, err error) {
	layout, ok := dosIntros[program]
	if !ok {
		return nil, nil, fmt.Errorf("unknown DOS startup program %s", program)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	if digest(data) != layout.packed {
		return nil, nil, fmt.Errorf("invalid DOS startup records: %s", path)
	}
	for range layout.slides {
		palettes = append(palettes, data[:layout.paletteSize])
		data = data[layout.paletteSize:]
	}
	return palettes, data, nil
}

// DOSIntroRecords copies only the edition's palette data and text stream
// from the local executable. Older table records remain readable.
func DOSIntroRecords(path, program string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	source, ok := standalone[program]
	if !ok || digest(b) != source.source {
		return nil, fmt.Errorf("unsupported standalone %s revision", program)
	}
	image := b[16*int(binary.LittleEndian.Uint16(b[8:])):]
	layout := dosIntros[program]
	var data []byte
	for _, offset := range layout.paletteOffsets {
		data = append(data, image[offset:offset+layout.paletteSize]...)
	}
	data = append(data, image[layout.credits.begin:layout.credits.end]...)
	if digest(data) != layout.packed {
		return nil, fmt.Errorf("unexpected DOS startup records for %s", program)
	}
	return data, nil
}
