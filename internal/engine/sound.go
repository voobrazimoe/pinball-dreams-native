package engine

import (
	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/music"

	"pinballdreams/internal/options"
)

// Music is the M mode.
func (e *Engine) Music() music.Mode { return e.music }

// SetMusic sets the M mode.
func (e *Engine) SetMusic(m music.Mode) { e.music = m }

// applyMusic hands the M mode to the sound driver.
func (e *Engine) applyMusic() {
	e.m.Sound.MusicOff = !e.music.Background()
	e.m.Sound.Mute = !e.music.JinglesOn()
}

// readOptions sees a table read DDPCOPTN.BIN. Its music option "off" would
// stop PD.EXE from asking for any music, jingles too, so the table always
// reads "on" and the option picks the M mode instead: off is effects only;
// on brings the music back if it was.
func (e *Engine) readOptions(name string, data []byte) {
	if name != "DDPCOPTN.BIN" || len(data) < 2 {
		return
	}
	switch data[1] {
	case 2:
		e.music = music.Effects
	case 1:
		if e.music == music.Effects {
			e.music = music.All
		}
	}
	data[1] = 1
}

// mix adds b's 16-bit samples onto a's, clipped.
func mix(a, b []byte) {
	for i := 0; i+1 < len(a) && i+1 < len(b); i += 2 {
		v := int(int16(uint16(a[i])|uint16(a[i+1])<<8)) + int(int16(uint16(b[i])|uint16(b[i+1])<<8))
		v = max(-32768, min(32767, v))
		a[i], a[i+1] = byte(v), byte(v>>8)
	}
}

// cycleMusic is the M key: music and jingles, jingles only, effects only,
// as in Fantasies (in the high score entry M stays a letter).
func (c *Core) cycleMusic() {
	m := c.e.Music().Next()
	c.e.SetMusic(m)
	if c.state != "" {
		options.SaveMusic(c.state, c.seed, m)
	}
	c.notice.Show(m.Notice(), c.now)
}
