package dos

import (
	"errors"
	"path/filepath"

	"pinballdreams/internal/vga"
)

// Saved is a table's machine between two of its states, when nothing but
// the main loop is on the stack: a fresh machine of the same table goes on
// from it. Open files are not part of it; the table has none then.
type Saved struct {
	Regs    [12]uint16
	Flags   [8]bool
	Mem     []byte
	Video   vga.Saved
	Blocks  [][2]uint16 // allocated memory: segment and size
	Module  string      // the music, from Root
	Order   int         // and its position
	Volume  int
	Jingle  bool
	Jump    uint16 // the driver's callback
	HasJump bool
}

// Save copies the machine.
func (m *Machine) Save() *Saved {
	c := m.C
	s := &Saved{
		Regs:  [12]uint16{c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP, c.SP, c.CS, c.DS, c.ES, c.SS},
		Flags: [8]bool{c.CF, c.ZF, c.SF, c.OF, c.AF, c.PF, c.DF, c.IF},
	}
	s.Update(m)
	return s
}

// Update takes m's memory, picture and sound of now, and leaves the
// registers, so the stack, as they were.
func (s *Saved) Update(m *Machine) {
	s.Mem = append(s.Mem[:0], m.C.Mem...)
	s.Video = m.VGA.Save()
	s.Blocks = s.Blocks[:0]
	for _, b := range m.blocks {
		s.Blocks = append(s.Blocks, [2]uint16{b.seg, b.size})
	}
	if d := m.Sound; d != nil {
		s.Module = ""
		if rel, err := filepath.Rel(m.Root, d.path); err == nil && d.Player != nil {
			s.Module, s.Order = filepath.ToSlash(rel), d.Player.Order
		}
		s.Volume, s.Jingle, s.Jump, s.HasJump = d.Volume, d.jingle, d.callback, d.callbackSeen
	}
}

// Restore puts s into a machine just loaded with the same table.
func (m *Machine) Restore(s *Saved) error {
	c := m.C
	if len(s.Mem) != len(c.Mem) {
		return errors.New("saved memory has the wrong size")
	}
	if m.Sound != nil && s.Module != "" {
		if !filepath.IsLocal(filepath.FromSlash(s.Module)) {
			return errors.New("saved music is outside the game")
		}
		if err := m.Sound.PlayModule(filepath.Join(m.Root, filepath.FromSlash(s.Module))); err != nil {
			return err
		}
		if p := m.Sound.Player; s.Order >= 0 && s.Order < len(p.Module.Orders) {
			p.Force(s.Order)
		}
		m.Sound.m, m.Sound.Volume, m.Sound.jingle = m, max(0, min(s.Volume, 256)), s.Jingle
		m.Sound.callback, m.Sound.callbackSeen = s.Jump, s.HasJump
	}
	if !m.VGA.Restore(s.Video) {
		return errors.New("saved picture is not whole")
	}
	copy(c.Mem, s.Mem)
	r, f := s.Regs, s.Flags
	c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP, c.SP = r[0], r[1], r[2], r[3], r[4], r[5], r[6], r[7]
	c.CS, c.DS, c.ES, c.SS = r[8], r[9], r[10], r[11]
	c.CF, c.ZF, c.SF, c.OF, c.AF, c.PF, c.DF, c.IF = f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7]
	m.blocks = nil
	for _, b := range s.Blocks {
		m.blocks = append(m.blocks, memBlock{b[0], b[1]})
	}
	return nil
}
