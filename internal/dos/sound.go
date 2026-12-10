package dos

import (
	"fmt"
	"os"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"
)

// Sound answers int 66h like the game's .SDR sound driver (the SB16.SDR
// interface): it loads the table's module, moves the song position and
// plays the game's effect samples on a music voice. A machine without one
// answers every call with 0, as tools/oracle.py does.
type Sound struct {
	Player *modplayer.Player
	Volume int // 0-256, set by the game (function 6)
	Log    bool

	mods map[string]*modplayer.Module
}

func NewSound() *Sound {
	return &Sound{Volume: 256, mods: map[string]*modplayer.Module{}, Log: os.Getenv("PD_SNDLOG") != ""}
}

func (s *Sound) int66(m *Machine) {
	c := m.C
	fn := c.AL()
	status := -1
	switch fn {
	case 0x06:
		s.Volume = min(int(c.CX), 256)
	case 0x10: // song position, 1-based; returns the old one
		old := 0
		if s.Player != nil {
			old = s.Player.Order
			s.Player.Force(max(int(c.BX)-1, 0) % max(s.Player.Module.Length, 1))
		}
		status = old & 0xFF
	case 0x11: // BL note, BH volume, CL sample, DL channel (all 1-based)
		if s.Player != nil {
			s.Player.Trigger(int(c.DX&0xFF)-1, int(c.CX&0xFF), int(c.BX&0xFF), int(c.BX>>8))
		}
	case 0x12: // DS:DX module file name
		path := m.path(c.DS, c.DX)
		mod, err := s.load(path)
		if err != nil {
			status = 1
			if s.Log {
				fmt.Fprintln(os.Stderr, "sound:", err)
			}
			break
		}
		s.Player = modplayer.New(mod)
	}
	if s.Log {
		fmt.Fprintf(os.Stderr, "int66 frame %d AX=%04X BX=%04X CX=%04X DX=%04X\n", m.Frame, c.AX, c.BX, c.CX, c.DX)
	}
	if status < 0 {
		c.AX = 0
	} else {
		c.AX = uint16(status)
	}
}

func (s *Sound) load(path string) (*modplayer.Module, error) {
	if mod, ok := s.mods[path]; ok {
		return mod, nil
	}
	d, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	mod, err := modplayer.Decode(d)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	s.mods[path] = mod
	return mod, nil
}

// Render mixes n stereo frames of the driver's output.
func (s *Sound) Render(n int) []byte {
	if s.Player == nil {
		return make([]byte, n*modplayer.BytesPerFrame)
	}
	out := s.Player.Render(n)
	if s.Volume < 256 {
		for i := 0; i+1 < len(out); i += 2 {
			v := int(int16(uint16(out[i])|uint16(out[i+1])<<8)) * s.Volume >> 8
			out[i], out[i+1] = byte(v), byte(v>>8)
		}
	}
	return out
}
