package gamedata

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
)

// AmigaFlipperPoses is the number of addressable poses per side.
const AmigaFlipperPoses = 17

// FloorWithFlippers returns the floor collision layer for the given poses.
// The static cells remain present. The left and right footprints set the
// low and next-lowest plane respectively.
func (t *AmigaTable) FloorWithFlippers(leftPose, rightPose int) (*AmigaBitplanes, error) {
	if t.Floor == nil || t.Floor.planes != amigaCollisionPlanes {
		return nil, fmt.Errorf("missing Amiga floor collision data")
	}
	floor := *t.Floor
	floor.data = bytes.Clone(floor.data)
	const rowBytes = PlayfieldWidth / 8
	for side, pose := range [2]int{leftPose, rightPose} {
		mask, err := t.FlipperMask(side, pose)
		if err != nil {
			return nil, err
		}
		bounds := floor.Bounds().Intersect(mask.Bounds())
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if mask.AlphaAt(x, y).A != 0 {
					at := (y*floor.planes+side)*rowBytes + x/8
					floor.data[at] |= 0x80 >> (x % 8)
				}
			}
		}
	}
	return &floor, nil
}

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
