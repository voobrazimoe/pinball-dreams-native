package engine

import (
	"os"
	"strconv"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/gamedata"
)

// The first three pictures have fixed holds. The title stays up for
// the rest of the selected CD track (one tick without a disc).
var introSlides = [...]struct {
	file string
	hold int
}{
	{"21STLOGO.VGA", 216}, {"SPIDER.VGA", 216}, {"PRESENTS.VGA", 144}, {"TITLE.VGA", 0},
}

func (e *Engine) playIntro(menu *dos.Machine, dir, arg string) {
	colors, err := assets.IntroColors(dir)
	if err != nil {
		return
	}
	var pictures [len(introSlides)][]byte
	for i, s := range introSlides {
		p, err := gamedata.FindFile(dir, s.file)
		if err != nil {
			return
		}
		pixels, err := os.ReadFile(p)
		if err != nil || len(pixels) != 320*200 {
			return
		}
		pictures[i] = pixels
	}
	e.intro, e.skipIntro = true, false
	defer func() {
		e.intro = false
		if menu.CD != nil {
			menu.CD.Stop()
			menu.CD = nil
		}
	}()
	tick := func() {
		if !e.handshake(menu) {
			menu.Stop()
		}
	}
	v := menu.VGA
	v.Mode13()
	clear(v.DAC[:])
	tick()
	if e.cd != nil {
		track, _ := strconv.Atoi(arg)
		disc := e.cd.Disc()
		if start, ok := disc.Start(track); ok {
			end, ok := disc.Start(track + 1)
			if !ok {
				end = disc.LeadOut()
			}
			e.cd.Play(start, end-start)
			menu.CD = e.cd
		}
	}
	for i, s := range introSlides {
		for j, px := range pictures[i] {
			v.Planes[j&3][j>>2] = px
		}
		pal := colors[i*assets.PaletteSize:][:assets.PaletteSize]
		// Palette changes take effect after retrace. The brightest step
		// of the original fade is 31/32, including during the hold.
		level := func(n int) {
			tick()
			for j, c := range pal {
				v.DAC[j/3][j%3] = uint8(int(c) * n / 32)
			}
		}
		tick()
		for n := 0; n < 32; n++ {
			level(n)
		}
		for held := 1; ; held++ {
			tick()
			if e.skipIntro {
				break
			}
			if s.hold != 0 {
				if held == s.hold {
					break
				}
			} else if e.cd == nil || !e.cd.Playing() {
				break
			}
		}
		for n := 31; n >= 0; n-- {
			level(n)
		}
		if e.skipIntro {
			break
		}
	}
	if menu.CD != nil {
		menu.CD.Stop()
		menu.CD = nil
	}
	tick()
}
