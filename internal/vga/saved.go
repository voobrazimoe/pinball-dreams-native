package vga

// Saved is what a table leaves on the card: all of VGA but the VESA and
// 640x480 modes, which only the Deluxe menu's history uses.
type Saved struct {
	Planes              [4][]byte
	Latch               [4]byte
	Index               [4]uint8 // sequencer, graphics, CRTC, attribute
	Seq, GC, CRTC, Attr []uint8
	AttrData            bool
	DAC                 []byte
	DACAt               [2]uint8 // the colour written and read next
	DACPart             [2]int   // and its component
	Retrace             uint8
}

// Save copies the state of the card.
func (v *VGA) Save() Saved {
	s := Saved{Latch: v.latch, Index: [4]uint8{v.seqIndex, v.gcIndex, v.crtcIndex, v.attrIndex},
		Seq: append([]uint8(nil), v.Seq[:]...), GC: append([]uint8(nil), v.GC[:]...),
		CRTC: append([]uint8(nil), v.CRTC[:]...), Attr: append([]uint8(nil), v.Attr[:]...), AttrData: v.attrData,
		DACAt: [2]uint8{v.dacWrite, v.dacRead}, DACPart: [2]int{v.dacWriteC, v.dacReadC}, Retrace: v.retrace}
	for i := range v.Planes {
		s.Planes[i] = append([]byte(nil), v.Planes[i][:]...)
	}
	for _, c := range v.DAC {
		s.DAC = append(s.DAC, c[:]...)
	}
	return s
}

// Restore puts a saved state back; false when it is not a whole one.
func (v *VGA) Restore(s Saved) bool {
	for i := range s.Planes {
		if len(s.Planes[i]) != len(v.Planes[i]) {
			return false
		}
	}
	if len(s.Seq) != len(v.Seq) || len(s.GC) != len(v.GC) || len(s.CRTC) != len(v.CRTC) || len(s.Attr) != len(v.Attr) || len(s.DAC) != 768 {
		return false
	}
	for _, part := range s.DACPart {
		if part < 0 || part > 2 {
			return false
		}
	}
	for i := range s.Planes {
		copy(v.Planes[i][:], s.Planes[i])
	}
	copy(v.Seq[:], s.Seq)
	copy(v.GC[:], s.GC)
	copy(v.CRTC[:], s.CRTC)
	copy(v.Attr[:], s.Attr)
	for i := range v.DAC {
		copy(v.DAC[i][:], s.DAC[3*i:])
	}
	v.latch, v.attrData, v.retrace = s.Latch, s.AttrData, s.Retrace
	v.seqIndex, v.gcIndex, v.crtcIndex, v.attrIndex = s.Index[0], s.Index[1], s.Index[2], s.Index[3]
	v.dacWrite, v.dacRead = s.DACAt[0], s.DACAt[1]
	v.dacWriteC, v.dacReadC = s.DACPart[0], s.DACPart[1]
	v.SVGA, v.Mode12 = false, false
	return true
}
