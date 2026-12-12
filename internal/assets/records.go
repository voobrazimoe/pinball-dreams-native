package assets

import (
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadSegment is the address used by the existing table and menu ports.
// Data pointers are relocated once, during import.
const LoadSegment = 0x110

type span struct{ begin, end int }
type layout struct {
	source, packed string
	SS, SP, Extra  uint16
	spans          []span
}

// Deluxe CD, offsets relative to the load image. Small initialized
// records in the code segment precede the main data segment. Omit
// instruction ranges, uninitialized scratch space and the MZ header.
// Both digests are pinned: a different release needs its own layout.
var layouts = map[string]layout{
	"PD.EXE": {
		source: "84cc7432d5d45c381c4555abfc04827224a201d79a1b87c308c511810785f6e1",
		packed: "f3fee3f4f64ca5ac08881ea22186aa6b9184ce7dde870a13db0b451da6fd03cf",
		SS:     0x550, SP: 0x200, Extra: 0x6f0,
		spans: []span{{0x27d5, 0x27e5}, {0x302c, 0x302e}, {0x4f11, 0x4f39}, {0x4f71, 0x509b}, {0x52f6, 0x52f8}, {0x54fa, 0x12a52}}},
	"PD2.EXE": {
		source: "7ed99d1efeffd9a429e161d581a492dd64314649c23068a8d8dfbec2490e3c1d",
		packed: "3bc0dec0b7af3676b7ee94f773fed5fd31a1c2079d0ec56bfdb8cfc0c0c13971",
		SS:     0x1968, SP: 0x200, Extra: 0x710,
		spans: []span{{0x301a, 0x301e}, {0x4ec0, 0x4ee8}, {0x4f21, 0x504b}, {0x52a6, 0x52a8}, {0x54aa, 0x12782}}},
	"DDPCMAIN.EXE": {
		source: "c5f5945b95766deaa6c4df1fd5ef8c05f6b80912a84d4dbbc968b694a3003b83",
		packed: "3aa684d298f7106049899e383f94f69eb80b17f4f7e42ec9f1dd9e780bb45346",
		SS:     0xe41, SP: 0x800, Extra: 0x81,
		spans: []span{{0x193, 0x195}, {0x63e, 0x642}, {0x19ca, 0x2bca}, {0x2e45, 0x2e46}, {0x30fc, 0x3119}, {0x344a, 0x344c}, {0x3593, 0x3599}, {0x38f1, 0x38f4}, {0x3edf, 0x3ee1}, {0x413e, 0x4150}, {0x4162, 0x41e5}, {0x421b, 0x4345}, {0x4474, 0xe40d}}},
}

func recordName(name string) string {
	return strings.TrimSuffix(strings.ToUpper(name), ".EXE") + ".PDA"
}

// FindFile looks name up in dir without regard to case.
func FindFile(dir, name string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if strings.EqualFold(e.Name(), name) {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return "", fmt.Errorf("%s not found in %s", name, dir)
}

// Find resolves a logical DOS program name to its local data records or
// the original file when working directly from a CD folder.
func Find(dir, name string) (string, error) {
	if p, err := FindFile(dir, recordName(name)); err == nil {
		return p, nil
	}
	return FindFile(dir, name)
}

// Image holds the initial memory and stack parameters for a port.
type Image struct {
	Selector              *Selector
	EffectPeriods         [4]uint16
	Bytes                 []byte
	SS, SP, Extra, CS, IP uint16
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

// ErrLegacyStandalone identifies an import missing some flipper heights.
var ErrLegacyStandalone = errors.New("DOS import needs updated flipper data. Choose the original DOS game folder again")

// Read also supports the original image for the translation oracle.
func Read(path string) (Image, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Image{}, err
	}
	if !strings.EqualFold(filepath.Ext(path), ".PDA") {
		return original(b)
	}
	name := strings.TrimSuffix(strings.ToUpper(filepath.Base(path)), ".PDA") + ".EXE"
	l, ok := layouts[name]
	hash := digest(b)
	if layout, found := standalone[name]; found {
		switch hash {
		case layout.packed:
			return unpackStandalone(name, b), nil
		case layout.legacy:
			return Image{}, ErrLegacyStandalone
		}
	}
	if !ok || hash != l.packed {
		return Image{}, fmt.Errorf("invalid Dreams data: %s", path)
	}
	data := make([]byte, l.spans[len(l.spans)-1].end)
	for _, s := range l.spans {
		n := copy(data[s.begin:s.end], b)
		b = b[n:]
	}
	return Image{Bytes: data, SS: l.SS, SP: l.SP, Extra: l.Extra}, nil
}

func original(b []byte) (Image, error) {
	if len(b) < 28 || string(b[:2]) != "MZ" {
		return Image{}, fmt.Errorf("not an MZ executable")
	}
	le := binary.LittleEndian
	h := func(off int) int { return int(le.Uint16(b[off:])) }
	start, end := 16*h(8), 512*h(4)
	if n := h(2); n != 0 {
		end -= 512 - n
	}
	rel, count := h(24), h(6)
	if start < 28 || start > end || end > len(b) || end-start > 0x100000-LoadSegment*16 || rel+4*count > start {
		return Image{}, fmt.Errorf("invalid MZ sizes")
	}
	img := b[start:end]
	for i := 0; i < count; i++ {
		off := rel + 4*i
		a := h(off) + 16*h(off+2)
		if a+2 > len(img) {
			return Image{}, fmt.Errorf("invalid MZ relocation")
		}
		le.PutUint16(img[a:], le.Uint16(img[a:])+LoadSegment)
	}
	return Image{Bytes: img, SS: uint16(h(14)), SP: uint16(h(16)), Extra: uint16(h(10)), CS: uint16(h(22)), IP: uint16(h(20))}, nil
}

// Import writes only recognized data to a private staging folder.
func Import(dir, name string) error {
	p, err := Find(dir, name)
	if err != nil {
		return err
	}
	if strings.EqualFold(filepath.Ext(p), ".PDA") {
		_, err = Read(p)
		return err
	}
	l, ok := layouts[name]
	b, err := os.ReadFile(p)
	if err != nil {
		return err
	}
	if !ok || digest(b) != l.source {
		return fmt.Errorf("unsupported %s revision", name)
	}
	img, err := original(b)
	if err != nil {
		return err
	}
	var packed []byte
	for _, s := range l.spans {
		packed = append(packed, img.Bytes[s.begin:s.end]...)
	}
	if digest(packed) != l.packed {
		return fmt.Errorf("unexpected %s data", name)
	}
	return os.WriteFile(filepath.Join(dir, recordName(name)), packed, 0600)
}
