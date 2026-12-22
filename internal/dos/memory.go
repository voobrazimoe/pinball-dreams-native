package dos

// memBlock is a block of conventional memory a program allocated.
type memBlock struct{ seg, size uint16 }

// alloc finds the first gap of n paragraphs between the program and the
// top of memory, as DOS's first fit does.
func (m *Machine) alloc(n uint16) (uint16, bool) {
	at := uint32(m.allocNext)
	for i, b := range m.blocks {
		if at+uint32(n) <= uint32(b.seg) {
			m.blocks = append(m.blocks[:i], append([]memBlock{{uint16(at), n}}, m.blocks[i:]...)...)
			return uint16(at), true
		}
		at = uint32(b.seg) + uint32(b.size)
	}
	if at+uint32(n) > memTop {
		return 0, false
	}
	m.blocks = append(m.blocks, memBlock{uint16(at), n})
	return uint16(at), true
}

// largest is the biggest free gap, in paragraphs.
func (m *Machine) largest() uint16 {
	at, most := uint32(m.allocNext), uint32(0)
	for _, b := range m.blocks {
		most = max(most, uint32(b.seg)-at)
		at = uint32(b.seg) + uint32(b.size)
	}
	return uint16(max(most, memTop-at))
}

func (m *Machine) free(seg uint16) bool {
	for i, b := range m.blocks {
		if b.seg == seg {
			m.blocks = append(m.blocks[:i], m.blocks[i+1:]...)
			return true
		}
	}
	// the program's own memory (its PSP block) and others DOS would know
	return seg < m.allocNext
}

// resize grows or shrinks an allocated block in place; the program's own
// block (below allocNext) always succeeds, as its size is not tracked.
func (m *Machine) resize(seg, n uint16) (bool, uint16) {
	for i, b := range m.blocks {
		if b.seg != seg {
			continue
		}
		end := uint32(memTop)
		if i+1 < len(m.blocks) {
			end = uint32(m.blocks[i+1].seg)
		}
		if uint32(seg)+uint32(n) > end {
			return false, uint16(end - uint32(seg))
		}
		m.blocks[i].size = n
		return true, n
	}
	return true, n
}
