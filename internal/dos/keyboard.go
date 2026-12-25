package dos

// SetKey sets or clears a scancode in the game's key_state bitmap.
func (m *Machine) SetKey(code uint8, down bool) {
	a := m.Prog.Vars["key_state"] + uint16(code>>3)
	b := m.C.RB(m.DataSeg, a)
	bit := uint8(1) << (code & 7)
	if down {
		b |= bit
	} else {
		b &^= bit
	}
	m.C.WB(m.DataSeg, a, b)
	if v, ok := m.Prog.Vars["last_scancode"]; ok {
		// the menu's keyboard handler keeps the last code (80h set for
		// E0-prefixed keys), make or break
		m.C.WB(m.DataSeg, v, code)
	}
}

// ReleaseKeys lets go of every key.
func (m *Machine) ReleaseKeys() {
	if v, ok := m.Prog.Vars["key_state"]; ok {
		a := int(m.DataSeg)*16 + int(v)
		clear(m.C.Mem[a : a+32])
	}
}

// SetBinding holds or releases the key named by a binding variable: a word
// with the key_state byte index in the low byte and the bit mask in the high.
func (m *Machine) SetBinding(v string, down bool) {
	if _, ok := m.Prog.Vars[v]; !ok {
		return
	}
	w := m.C.RW(m.DataSeg, m.Prog.Vars[v])
	a := m.Prog.Vars["key_state"] + w&0xFF
	b := m.C.RB(m.DataSeg, a)
	if down {
		b |= uint8(w >> 8)
	} else {
		b &^= uint8(w >> 8)
	}
	m.C.WB(m.DataSeg, a, b)
}

// BindingCode is the make code of the key a binding variable names.
func (m *Machine) BindingCode(v string) uint8 {
	w := m.C.RW(m.DataSeg, m.Prog.Vars[v])
	code := uint8(w) << 3
	for mask := uint8(w >> 8); mask > 1; mask >>= 1 {
		code++
	}
	return code
}
