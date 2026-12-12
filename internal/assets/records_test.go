package assets

import (
	"encoding/binary"
	"testing"
)

func TestLayouts(t *testing.T) {
	for name, l := range layouts {
		end := 0
		for _, s := range l.spans {
			if s.begin < end || s.end <= s.begin {
				t.Fatalf("%s: invalid span %+v", name, s)
			}
			end = s.end
		}
	}
}

func TestOriginalRejectsInvalidSizesAndRelocations(t *testing.T) {
	b := make([]byte, 64)
	copy(b, "MZ")
	le := binary.LittleEndian
	le.PutUint16(b[2:], 64)
	le.PutUint16(b[4:], 1)
	le.PutUint16(b[8:], 2)
	le.PutUint16(b[24:], 28)
	le.PutUint16(b[6:], 1)
	img, err := original(b)
	if err != nil || len(img.Bytes) != 32 || le.Uint16(img.Bytes) != LoadSegment {
		t.Fatal("valid test relocation", err)
	}
	for _, bad := range []struct{ off, value int }{{8, 0}, {8, 5}, {4, 0}, {6, 2}, {24, 33}, {28, 31}, {30, 0xffff}} {
		d := append([]byte(nil), b...)
		le.PutUint16(d[bad.off:], uint16(bad.value))
		if _, err := original(d); err == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}
