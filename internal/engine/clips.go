package engine

import (
	"pinballdreams/internal/assets"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/fli"
)

// clipNames are DDFLIPLY's: its argument 1-8 is the table's clip, 0 the
// intro's parts.
var clipNames = map[string][]string{
	"0": {"SPIN21ST.FLI", "INTRO_P1.FLI", "INTRO_P2.FLI", "INTRO_P3.FLI"},
	"1": {"IGNITION.FLI"}, "2": {"STEELWHL.FLI"}, "3": {"BEATBOX.FLI"}, "4": {"NIGHTMRE.FLI"},
	"5": {"NEPTUNE.FLI"}, "6": {"SAFARI.FLI"}, "7": {"REVENGE.FLI"}, "8": {"STALLTRN.FLI"},
}

// playClips shows the clips for arg on the menu's screen (mode 13h), at
// each clip's own speed; a key or a click skips the rest.
func (e *Engine) playClips(menu *dos.Machine, dir, arg string) {
	v := menu.VGA
	e.clip, e.skipClip = true, false
	defer func() { e.clip = false }()
	for _, name := range clipNames[arg] {
		p, err := assets.FindFile(dir, name)
		if err != nil {
			continue
		}
		a, err := fli.Open(p)
		if err != nil {
			continue
		}
		v.Mode13()
		for {
			ok, err := a.Next()
			if !ok || err != nil {
				break
			}
			for i, c := range a.Palette {
				v.DAC[i] = c
			}
			v.Draw(0, a.Pixels[:])
			for t := 0; t < a.Speed; t++ {
				if !e.handshake(menu) {
					menu.Stop()
				}
				if e.skipClip {
					return
				}
			}
		}
	}
}
