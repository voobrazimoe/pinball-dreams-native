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
	// MusicOff silences the module's notes; the game's effects still play
	// (the shared app's M key; the original has no music switch).
	MusicOff bool
	// Mute silences jingles too (M's effects only)
	Mute bool
	// jingle is set while a jingle plays (a music track other than the
	// background tracks 0 and 1); MusicOff leaves jingles audible, as
	// Fantasies does
	jingle bool
	Log    bool

	mods map[string]*modplayer.Module
	path string // the module Player plays

	// the game's far callback (function 13h), which the driver calls at
	// every position jump (Bxx) of the module
	m            *Machine
	callback     uint16
	callbackSeen bool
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
	case 0x10: // BX: the order to play (SB16.SDR keeps BX-1 and advances); returns the old one
		old := 0
		if s.Player != nil {
			old = s.Player.Order
			s.Player.Force(int(c.BX) & 0x7F)
		}
		// the game's music state holds the track it asked for
		if seg, ok := m.Prog.Segs["music_state"]; ok {
			s.jingle = c.RB(seg, 0) >= 2
		}
		status = old & 0xFF
	case 0x13: // ES:DX: the game's far callback for position jumps
		s.m, s.callback, s.callbackSeen = m, c.DX, true
	case 0x11: // BL note, BH volume, CL sample, DL channel (all 1-based)
		if s.Player != nil {
			channel, sample, volume := int(c.DL())-1, int(c.CL()), int(c.BH())
			// The original Dreams I mixer takes a hardware period per table.
			// Dreams II and Deluxe use note numbers and MOD finetune.
			if m.effectPeriods != [4]uint16{} {
				table := m.DataByte("table_number")
				if table < 4 {
					s.Player.TriggerPeriod(channel, sample, int(m.effectPeriods[table]), volume)
				}
			} else {
				s.Player.Trigger(channel, sample, int(c.BL()), volume)
			}
		}
	case 0x12: // DS:DX module file name
		path := m.path(c.DS, c.DX)
		if err := s.PlayModule(path); err != nil {
			status = 1
			if s.Log {
				fmt.Fprintln(os.Stderr, "sound:", err)
			}
			break
		}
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

// jump runs the game's callback at a position jump to order next, as
// SB16.SDR does: AL (and AH) hold the jump's target, and the order played
// next is the AL the callback returns. The game returns there to the music
// that played before a jingle, whose module position jumps onto itself.
func (s *Sound) jump(next int) int {
	if !s.callbackSeen || s.m == nil {
		return next
	}
	c := s.m.C
	saved := *c
	c.AX = uint16(next)<<8 | uint16(next)
	c.Push(c.CS)
	c.Push(0)
	c.Call(s.callback)
	if c.Resume(0) {
		panic("sound: the driver callback did not return")
	}
	al := int(c.AL())
	*c = saved
	if al&0x7F != next {
		// the callback goes back to the music before the jingle
		s.jingle = false
	}
	if s.Log {
		fmt.Fprintf(os.Stderr, "jump frame %d to %d, callback %d\n", s.m.Frame, next, al)
	}
	return al & 0x7F
}

// PlayModule starts a fresh player for a cached module.
func (s *Sound) PlayModule(path string) error {
	mod, err := s.load(path)
	if err != nil {
		return err
	}
	s.Player, s.path = modplayer.New(mod), path
	s.Player.Jump = s.jump
	return nil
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
	s.Player.MusicOff = s.Mute || s.MusicOff && !s.jingle
	out := s.Player.Render(n)
	if s.Volume < 256 {
		for i := 0; i+1 < len(out); i += 2 {
			v := int(int16(uint16(out[i])|uint16(out[i+1])<<8)) * s.Volume >> 8
			out[i], out[i+1] = byte(v), byte(v>>8)
		}
	}
	return out
}
