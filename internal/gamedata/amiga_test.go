package gamedata

import (
	"bytes"
	"image"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

func TestAmigaBitplanes(t *testing.T) {
	bits := &AmigaBitplanes{data: make([]byte, 2*3*40), rows: 2, planes: 3}
	bits.data[0] = 0x80
	bits.data[80] = 0x80
	bits.data[120+40+39] = 1
	if got := bits.At(0, 0); got != 5 {
		t.Errorf("first pixel kind = %d, want 5", got)
	}
	if got := bits.At(319, 1); got != 2 {
		t.Errorf("last pixel kind = %d, want 2", got)
	}
	if got := bits.At(320, 1); got != 0 {
		t.Errorf("out-of-bounds kind = %d, want 0", got)
	}
}

func TestAmigaFlipperMask(t *testing.T) {
	table := AmigaTable{
		FlipperFrames: bytes.Repeat([]byte{0xff}, 9*43*64),
		Records: AmigaTableRecords{
			Flippers: [2]media.DreamsFlipper{{DrawX: 80, Y: 460}, {DrawX: 144, Y: 460}},
		},
	}
	table.FlipperFrames[16+64+32+7] = 0xfe
	mask, err := table.FlipperMask(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := image.Rect(144, 439, 208, 482); mask.Bounds() != want {
		t.Fatalf("bounds %v, want %v", mask.Bounds(), want)
	}
	if mask.AlphaAt(207, 440).A != 255 || mask.AlphaAt(206, 440).A != 0 {
		t.Fatal("wrong flipper shape or scanline order")
	}
	other, err := table.FlipperMask(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if other.AlphaAt(207, 440).A != 0 {
		t.Fatal("neighboring pose reads the same frame slot")
	}
}
