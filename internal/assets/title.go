package assets

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
)

// Title is the title picture of an imported edition, as its intro shows it.
type Title struct {
	Picture *image.RGBA     // 320x200, on a 4:3 screen
	Logo    image.Rectangle // the part with the game's name
	Ground  image.Rectangle // a part with nothing but the ground around it
}

// ReadTitle reads it from the folder of an import. Imports made before the
// DOS intros were supported have none.
func ReadTitle(dir string) (*Title, error) {
	if deluxe, err := FindFile(dir, "DELUXE"); err == nil {
		colors, err := IntroColors(deluxe)
		if err != nil {
			return nil, err
		}
		return readTitle(deluxe, "TITLE.VGA", colors[3*PaletteSize:], image.Rect(50, 22, 270, 156), image.Rect(0, 150, 320, 200))
	}
	for _, e := range [...]struct {
		folder, program string
		logo, ground    image.Rectangle
	}{
		{"DREAMS1", "PD.EXE", image.Rect(52, 47, 304, 155), image.Rect(0, 2, 200, 24)},
		{"DREAMS2", "PD2.EXE", image.Rect(56, 44, 270, 160), image.Rect(0, 0, 40, 200)},
	} {
		root, err := FindFile(dir, e.folder)
		if err != nil {
			continue
		}
		intro, err := FindFile(root, DOSIntroFolder)
		if err != nil {
			return nil, err
		}
		palettes, _, err := ReadDOSIntro(filepath.Join(intro, DOSIntroData), e.program)
		if err != nil {
			return nil, err
		}
		last := len(palettes) - 1
		return readTitle(intro, DOSIntroSlides(e.program)[last].File, palettes[last], e.logo, e.ground)
	}
	return nil, fmt.Errorf("no edition of Dreams in %s", dir)
}

func readTitle(dir, name string, colors []byte, logo, ground image.Rectangle) (*Title, error) {
	path, err := FindFile(dir, name)
	if err != nil {
		return nil, err
	}
	dots, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	const w, h = 320, 200
	if len(dots) != w*h {
		return nil, fmt.Errorf("invalid picture %s", path)
	}
	var palette [256]color.RGBA
	for i := range palette {
		palette[i].A = 0xFF
		if 3*i+3 <= len(colors) {
			c := colors[3*i:]
			palette[i] = color.RGBA{dac(c[0]), dac(c[1]), dac(c[2]), 0xFF}
		}
	}
	t := &Title{image.NewRGBA(image.Rect(0, 0, w, h)), logo, ground}
	for i, dot := range dots {
		t.Picture.SetRGBA(i%w, i/w, palette[dot])
	}
	return t, nil
}

// dac widens the six bits of a VGA colour.
func dac(x byte) byte { return byte(int(x&63) * 255 / 63) }
