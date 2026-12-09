// Package dosexe reads the load image of a 16-bit DOS MZ program.
package dosexe

import (
	"encoding/binary"
	"fmt"
	"os"
)

// Image is a program's load image: the bytes the loader copies to memory,
// without the MZ header. Segment values are relative to the load segment.
type Image struct {
	Bytes []byte
}

// Read loads path and strips the MZ header.
func Read(path string) (*Image, error) {
	d, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(d) < 0x1C || d[0] != 'M' || d[1] != 'Z' {
		return nil, fmt.Errorf("%s: not an MZ program", path)
	}
	lastPage := int(binary.LittleEndian.Uint16(d[2:]))
	pages := int(binary.LittleEndian.Uint16(d[4:]))
	header := int(binary.LittleEndian.Uint16(d[8:])) * 16
	size := pages * 512
	if lastPage != 0 {
		size -= 512 - lastPage
	}
	if header > size || size > len(d) {
		return nil, fmt.Errorf("%s: bad MZ sizes", path)
	}
	return &Image{Bytes: d[header:size]}, nil
}

// At returns n bytes at segment:offset.
func (im *Image) At(seg, off uint16, n int) ([]byte, error) {
	a := int(seg)*16 + int(off)
	if a < 0 || a+n > len(im.Bytes) {
		return nil, fmt.Errorf("%04X:%04X+%d outside the image", seg, off, n)
	}
	return im.Bytes[a : a+n], nil
}

// Word reads a little-endian word at segment:offset.
func (im *Image) Word(seg, off uint16) (uint16, error) {
	b, err := im.At(seg, off, 2)
	if err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint16(b), nil
}
