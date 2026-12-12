package engine

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
)

type dosIntro struct {
	slides                      []assets.DOSSlide
	pictures, palettes, credits [][]byte
	music                       string
}

// Load the data before starting the engine goroutine. Existing installs
// without the optional startup folder still open at the selector.
func loadDOSIntro(path, program string) (*dosIntro, error) {
	dir, err := assets.FindFile(filepath.Dir(path), assets.DOSIntroFolder)
	if err != nil {
		return nil, nil
	}
	read := func(name string) ([]byte, error) { return os.ReadFile(filepath.Join(dir, name)) }
	palettes, script, err := assets.ReadDOSIntro(filepath.Join(dir, assets.DOSIntroData), program)
	if err != nil {
		return nil, err
	}
	intro := &dosIntro{slides: assets.DOSIntroSlides(program), palettes: palettes, music: filepath.Join(dir, "INTRO.MOD")}
	for _, slide := range intro.slides {
		pic, err := read(slide.File)
		if err != nil {
			return nil, err
		}
		if len(pic) != 320*200 {
			return nil, fmt.Errorf("invalid DOS slide %s", slide.File)
		}
		intro.pictures = append(intro.pictures, pic)
	}
	font, err := read("FONT.SPR")
	if err != nil {
		return nil, err
	}
	for _, line := range bytes.Split(bytes.TrimSuffix(script, []byte{'{'}), []byte("\r\n")) {
		row, err := creditLine(line, font)
		if err != nil {
			return nil, err
		}
		intro.credits = append(intro.credits, row)
	}
	return intro, nil
}

// The credits use one bit per pixel. A character code indexes a table of
// offsets to width, height, flags and a row-major one-plane bitmap.
func creditLine(line, font []byte) ([]byte, error) {
	const stride = 640 / 8
	const rows = 26
	type glyph struct {
		width, height int
		bits          []byte
	}
	var glyphs []glyph
	width := 0
	for _, c := range line {
		index := 2 * (int(c) - '0')
		if index < 0 {
			continue
		}
		if index+2 > len(font) {
			return nil, fmt.Errorf("invalid DOS credits character")
		}
		offset := int(binary.LittleEndian.Uint16(font[index:]))
		if offset+4 > len(font) {
			return nil, fmt.Errorf("invalid DOS credits font offset")
		}
		w, h := int(binary.LittleEndian.Uint16(font[offset:]))/8, int(font[offset+2])
		start, end := offset+4, offset+4+w*h
		if w == 0 || width+w > stride || h >= rows || end > len(font) {
			return nil, fmt.Errorf("invalid DOS credits glyph")
		}
		width += w
		glyphs = append(glyphs, glyph{w, h, font[start:end]})
	}
	row := make([]byte, stride*rows)
	x := (stride - width) / 2
	for _, g := range glyphs {
		for y := range g.height {
			copy(row[(y+1)*stride+x:], g.bits[y*g.width:][:g.width])
		}
		x += g.width
	}
	return row, nil
}

func (e *Engine) playDOSIntro(m *dos.Machine, intro *dosIntro, id int) {
	e.intro, e.skipIntro = true, false
	defer func() { e.intro = false }()
	v := m.VGA
	v.Mode13()
	clear(v.DAC[:])
	// The first game fades in single retraces, the second waits twice
	// per palette step. A click or key uses the host's normal skip action.
	retraces := id
	wait := func(frames int) bool {
		for range frames {
			m.NextFrame()
			if e.skipIntro {
				return false
			}
		}
		return true
	}
	for i, slide := range intro.slides {
		for j, px := range intro.pictures[i] {
			v.Planes[j&3][j>>2] = px
		}
		level := func(step int) bool {
			for j, x := range intro.palettes[i] {
				v.DAC[j/3][j%3] = byte(int(x)*step/16) & 63
			}
			return wait(retraces)
		}
		for n := 0; n < 16; n++ {
			if !level(n) {
				return
			}
		}
		if !wait(slide.HoldFrames) {
			return
		}
		for n := 15; n >= 0; n-- {
			if !level(n) {
				return
			}
		}
	}
	// The credits use the original 640x200 monochrome scroll. Each band of
	// glyphs enters at the bottom, one scanline at each game tick.
	v.SetMode12()
	v.CRTC[7] &^= 0x42
	v.CRTC[0x12] = 199
	v.DAC[1] = [3]byte{63, 63, 63}
	plane := v.Planes[0][:80*200]
	for _, line := range intro.credits {
		for j := 0; j < len(line); j += 80 {
			copy(plane, plane[80:])
			copy(plane[len(plane)-80:], line[j:j+80])
			if !wait(1) {
				return
			}
		}
	}
}
