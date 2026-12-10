// Package fli decodes Autodesk Animator FLI animations (320x200, 256
// colours), the table clips and intro parts of Pinball Dreams Deluxe.
package fli

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
)

// Width and Height of every FLI frame.
const (
	Width  = 320
	Height = 200
)

// Anim plays an FLI frame by frame into Pixels and Palette.
type Anim struct {
	Frames  int // frames to show (the ring frame back to the first is not)
	Speed   int // ticks of 1/70 s per frame
	Pixels  [Width * Height]byte
	Palette [256][3]byte // 6-bit VGA values
	data    []byte
	off     int
	shown   int
}

// Open reads an FLI file.
func Open(path string) (*Anim, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse takes an FLI file's bytes.
func Parse(b []byte) (*Anim, error) {
	if len(b) < 128 || binary.LittleEndian.Uint16(b[4:]) != 0xAF11 {
		return nil, errors.New("not an FLI animation")
	}
	a := &Anim{data: b, off: 128}
	a.Frames = int(binary.LittleEndian.Uint16(b[6:]))
	if w, h := binary.LittleEndian.Uint16(b[8:]), binary.LittleEndian.Uint16(b[10:]); w != Width || h != Height {
		return nil, fmt.Errorf("FLI of %dx%d", w, h)
	}
	a.Speed = max(1, int(binary.LittleEndian.Uint16(b[16:])))
	return a, nil
}

// Next decodes the next frame; false after the last one.
func (a *Anim) Next() (bool, error) {
	if a.shown >= a.Frames || a.off+16 > len(a.data) {
		return false, nil
	}
	size := int(binary.LittleEndian.Uint32(a.data[a.off:]))
	if size < 16 || a.off+size > len(a.data) || binary.LittleEndian.Uint16(a.data[a.off+4:]) != 0xF1FA {
		return false, fmt.Errorf("bad frame %d", a.shown)
	}
	chunks := int(binary.LittleEndian.Uint16(a.data[a.off+6:]))
	frame := a.data[a.off+16 : a.off+size]
	a.off += size
	a.shown++
	for i := 0; i < chunks && len(frame) >= 6; i++ {
		n := int(binary.LittleEndian.Uint32(frame))
		if n < 6 {
			return false, fmt.Errorf("bad chunk in frame %d", a.shown)
		}
		// some writers count a pad byte the frame does not hold
		n = min(n, len(frame))
		if err := a.chunk(binary.LittleEndian.Uint16(frame[4:]), frame[6:n]); err != nil {
			return false, fmt.Errorf("frame %d: %w", a.shown, err)
		}
		frame = frame[n:]
	}
	return true, nil
}

var errShort = errors.New("chunk ends early")

func (a *Anim) chunk(kind uint16, d []byte) error {
	switch kind {
	case 4, 11: // colours, 8- or 6-bit
		shift := 0
		if kind == 4 {
			shift = 2
		}
		if len(d) < 2 {
			return errShort
		}
		packets := int(binary.LittleEndian.Uint16(d))
		d = d[2:]
		idx := 0
		for p := 0; p < packets; p++ {
			if len(d) < 2 {
				return errShort
			}
			idx += int(d[0])
			n := int(d[1])
			if n == 0 {
				n = 256
			}
			d = d[2:]
			if len(d) < 3*n {
				return errShort
			}
			for i := 0; i < n && idx < 256; i++ {
				a.Palette[idx] = [3]byte{d[0] >> shift & 0x3F, d[1] >> shift & 0x3F, d[2] >> shift & 0x3F}
				d = d[3:]
				idx++
			}
		}
	case 13: // black
		clear(a.Pixels[:])
	case 16: // copy
		if len(d) < len(a.Pixels) {
			return errShort
		}
		copy(a.Pixels[:], d)
	case 15: // byte run
		for y := 0; y < Height; y++ {
			if len(d) < 1 {
				return errShort
			}
			d = d[1:] // packet count, unused
			row := a.Pixels[y*Width : (y+1)*Width]
			for x := 0; x < Width; {
				if len(d) < 1 {
					return errShort
				}
				c := int8(d[0])
				d = d[1:]
				if c >= 0 {
					if len(d) < 1 {
						return errShort
					}
					for i := 0; i < int(c) && x < Width; i++ {
						row[x] = d[0]
						x++
					}
					d = d[1:]
				} else {
					n := int(-c)
					if len(d) < n {
						return errShort
					}
					x += copy(row[x:], d[:n])
					d = d[n:]
				}
			}
		}
	case 12: // line compressed
		if len(d) < 4 {
			return errShort
		}
		y := int(binary.LittleEndian.Uint16(d))
		lines := int(binary.LittleEndian.Uint16(d[2:]))
		d = d[4:]
		for l := 0; l < lines && y < Height; l, y = l+1, y+1 {
			if len(d) < 1 {
				return errShort
			}
			packets := int(d[0])
			d = d[1:]
			row := a.Pixels[y*Width : (y+1)*Width]
			x := 0
			for p := 0; p < packets; p++ {
				if len(d) < 2 {
					return errShort
				}
				x += int(d[0])
				c := int8(d[1])
				d = d[2:]
				if c >= 0 {
					n := int(c)
					if len(d) < n {
						return errShort
					}
					if x < Width {
						copy(row[x:], d[:n])
					}
					x += n
					d = d[n:]
				} else {
					n := int(-c)
					if len(d) < 1 {
						return errShort
					}
					for i := 0; i < n; i++ {
						if x < Width {
							row[x] = d[0]
						}
						x++
					}
					d = d[1:]
				}
			}
		}
	}
	return nil
}
