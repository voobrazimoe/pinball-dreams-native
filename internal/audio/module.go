// Package audio plays the game's four-channel ProTracker modules. The
// player comes from the Pinball Fantasies port.
package audio

import (
	"encoding/binary"
	"fmt"
)

const Rate = 48000

type Sample struct {
	Name                  string
	PCM                   []int8
	Volume, Fine          int
	LoopStart, LoopLength int
}
type Note struct{ Sample, Period, Effect, Param int }
type Module struct {
	Orders   []int
	Patterns [][64][4]Note
	Samples  [31]Sample
	Length   int // song length: playing on past it starts over
}

// Decode reads a 31-sample four-channel M.K. module with all 128 order
// slots: the game jumps to positions past the song length byte.
func Decode(data []byte) (*Module, error) {
	if len(data) < 1084 || string(data[1080:1084]) != "M.K." {
		return nil, fmt.Errorf("not a four-channel M.K. module")
	}
	orders := 128
	maxPattern := 0
	for _, p := range data[952 : 952+orders] {
		if int(p) > maxPattern {
			maxPattern = int(p)
		}
	}
	if 1084+(maxPattern+1)*1024 > len(data) {
		return nil, fmt.Errorf("truncated MOD patterns")
	}
	m, err := decodeModuleWithOrders(data, false, orders)
	if err != nil {
		return nil, err
	}
	m.Length = max(1, int(data[950]))
	return m, nil
}

func decodeModuleWithOrders(data []byte, omittedSilentSamples bool, orderCount int) (*Module, error) {
	m := &Module{}
	maxPattern := 0
	for _, v := range data[952 : 952+orderCount] {
		m.Orders = append(m.Orders, int(v))
		if int(v) > maxPattern {
			maxPattern = int(v)
		}
	}
	m.Patterns = make([][64][4]Note, maxPattern+1)
	for p := range m.Patterns {
		for r := 0; r < 64; r++ {
			for c := 0; c < 4; c++ {
				o := 1084 + p*1024 + r*16 + c*4
				q := data[o : o+4]
				m.Patterns[p][r][c] = Note{int(q[0]&240) | int(q[2]>>4), int(q[0]&15)<<8 | int(q[1]), int(q[2] & 15), int(q[3])}
			}
		}
	}
	off := 1084 + len(m.Patterns)*1024
	for i := range m.Samples {
		h := data[20+i*30 : 50+i*30]
		s := &m.Samples[i]
		s.Name = string(h[:22])
		n := int(binary.BigEndian.Uint16(h[22:])) * 2
		s.Volume = int(h[25])
		s.Fine = int(h[24] & 15)
		if s.Fine >= 8 {
			s.Fine -= 16
		}
		s.LoopStart = int(binary.BigEndian.Uint16(h[26:])) * 2
		s.LoopLength = int(binary.BigEndian.Uint16(h[28:])) * 2
		s.PCM = make([]int8, n)
		// Supplied INTRO.MOD omits unused silent slots 21..31 and appends
		// the two-byte INTRO checksum instead. No playable sample is truncated.
		if omittedSilentSamples && i >= 20 && n == 2 {
			continue
		}
		if n > len(data)-off {
			return nil, fmt.Errorf("truncated MOD sample %d", i+1)
		}
		for j := range s.PCM {
			s.PCM[j] = int8(data[off+j])
		}
		off += n
	}
	return m, nil
}
