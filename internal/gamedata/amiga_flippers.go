package gamedata

import (
	"fmt"
	"image"
	"image/color"
)

// AmigaFlipperPoses is the number of addressable poses per side.
const AmigaFlipperPoses = 17

// FlipperMask returns the opaque footprint of a stored flipper pose in
// playfield coordinates. Both planes set at a pixel means transparent.
func (t *AmigaTable) FlipperMask(side, pose int) (*image.Alpha, error) {
	if side < 0 || side >= len(t.Records.Flippers) {
		return nil, fmt.Errorf("invalid flipper side %d", side)
	}
	if pose < 0 || pose >= AmigaFlipperPoses {
		return nil, fmt.Errorf("flipper pose must be 0–%d", AmigaFlipperPoses-1)
	}
	if len(t.FlipperFrames) != 9*43*64 {
		return nil, fmt.Errorf("flipper poses require a new export with pdimport -amiga-media")
	}
	const (
		width      = 64
		height     = 43
		planeBytes = 32
		rowBytes   = 2 * planeBytes
	)
	record := t.Records.Flippers[side]
	x, y := record.DrawX, record.Y-21
	mask := image.NewAlpha(image.Rect(x, y, x+width, y+height))
	start := (pose/2)*height*rowBytes + side*16 + (pose%2)*8
	for row := range height {
		for column := range width / 8 {
			at := start + row*rowBytes + column
			opaque := ^(t.FlipperFrames[at] & t.FlipperFrames[at+planeBytes])
			for bit := range 8 {
				if opaque&(0x80>>bit) != 0 {
					mask.SetAlpha(x+column*8+bit, y+row, color.Alpha{A: 255})
				}
			}
		}
	}
	return mask, nil
}
