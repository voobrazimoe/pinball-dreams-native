package gamedata

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"
)

// AmigaTableNames lists the directory names in the imported bundle.
var AmigaTableNames = [4]string{"Ignition", "SteelWheel", "BeatBox", "Nightmare"}

const (
	amigaFloorRows       = 532
	amigaRampRows        = 512
	amigaCollisionPlanes = 3
)

// AmigaTableRecords is the metadata stored in an imported table.json.
type AmigaTableRecords struct {
	Serve        *media.DreamsServePoint  `json:"serve,omitempty"`
	Flippers     [2]media.DreamsFlipper   `json:"flippers"`
	LampGroups   [][]media.DreamsLamp     `json:"lampGroups"`
	RampSwitches []media.DreamsRampSwitch `json:"rampSwitches,omitempty"`
	Zones        *media.DreamsZones       `json:"zones,omitempty"`
}

// AmigaTable holds the resources from one imported Amiga table directory.
type AmigaTable struct {
	Playfield     *image.Paletted
	Floor         *AmigaBitplanes
	Ramps         *AmigaBitplanes
	BallOcclusion *AmigaBitplanes
	RampOcclusion *AmigaBitplanes
	BallSprite    []byte
	FlipperFrames []byte
	Records       AmigaTableRecords
}

// AmigaBitplanes stores scanline-interleaved planes, low bit first.
type AmigaBitplanes struct {
	data         []byte
	rows, planes int
}

func (b *AmigaBitplanes) Bounds() image.Rectangle {
	return image.Rect(0, 0, PlayfieldWidth, b.rows)
}

// At returns the source plane value at a pixel. Coordinates outside the
// stored image have value zero.
func (b *AmigaBitplanes) At(x, y int) uint8 {
	if x < 0 || x >= PlayfieldWidth || y < 0 || y >= b.rows {
		return 0
	}
	const rowBytes = PlayfieldWidth / 8
	at := (y*b.planes)*rowBytes + x/8
	var pixel uint8
	for plane := range b.planes {
		pixel |= ((b.data[at+plane*rowBytes] >> (7 - x%8)) & 1) << plane
	}
	return pixel
}

// LoadAmigaTable opens a table written by pdimport -amiga-media. Its
// collision kinds come from the original mask planes and use the Amiga
// coordinate system.
func LoadAmigaTable(root string, number int) (*AmigaTable, error) {
	if number < 0 || number >= len(AmigaTableNames) {
		return nil, fmt.Errorf("no Amiga table %d", number)
	}
	dir := filepath.Join(root, AmigaTableNames[number])
	playfield, err := readAmigaPlayfield(filepath.Join(dir, "playfield.png"))
	if err != nil {
		return nil, err
	}
	t := &AmigaTable{Playfield: playfield}
	t.Floor, err = readAmigaPlanes(dir, "floor-collision.bin", amigaFloorRows, amigaCollisionPlanes)
	if err != nil {
		return nil, err
	}
	if number != 0 {
		t.Ramps, err = readAmigaPlanes(dir, "ramp-collision.bin", amigaRampRows, amigaCollisionPlanes)
		if err != nil {
			return nil, err
		}
	}
	t.BallOcclusion, err = readAmigaPlanes(dir, "ball-occlusion.bin", 516, 1)
	if err != nil {
		return nil, err
	}
	if number != 0 {
		t.RampOcclusion, err = readAmigaPlanes(dir, "ramp-ball-occlusion.bin", 516, 1)
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}
	t.BallSprite, err = readAmigaRegion(filepath.Join(dir, "ball-sprite.bin"), 15*8)
	if err != nil {
		return nil, err
	}
	// Earlier bundles are usable for geometry inspection. On ramp
	// tables their flipper file starts in the ramp occlusion region.
	if number == 0 || t.RampOcclusion != nil {
		t.FlipperFrames, err = readAmigaRegion(filepath.Join(dir, "flipper-frames.bin"), 9*43*64)
		if err != nil {
			return nil, err
		}
	}
	path := filepath.Join(dir, "table.json")
	records, err := readAmigaFile(path, 256<<10)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(records, &t.Records); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := validateAmigaRecords(t.Records, t.Ramps != nil); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return t, nil
}

func validateAmigaRecords(records AmigaTableRecords, hasRamps bool) error {
	if serve := records.Serve; serve != nil &&
		(serve.X < 0 || serve.X >= PlayfieldWidth || serve.Y < 0 || serve.Y >= PlayfieldHeight) {
		return fmt.Errorf("invalid ball serve point")
	}
	for i, side := range []string{"left", "right"} {
		f := records.Flippers[i]
		if f.Side != side || f.X < 0 || f.X >= PlayfieldWidth || f.Y < 0 || f.Y >= PlayfieldHeight ||
			f.DrawX < 0 || f.DrawX >= PlayfieldWidth || f.DrawX%16 != 0 {
			return fmt.Errorf("invalid %s flipper position", side)
		}
	}
	for _, group := range records.LampGroups {
		for _, lamp := range group {
			if len(lamp.Mask) == 0 && lamp.Width == 0 && lamp.Height == 0 {
				continue
			}
			// The stored width is padded to blitter words. The last
			// word can extend past the right edge of the playfield.
			if lamp.X < 0 || lamp.X >= PlayfieldWidth || lamp.Y < 0 || lamp.Y >= PlayfieldHeight ||
				lamp.Width < 16 || lamp.Width > PlayfieldWidth || lamp.Width%16 != 0 ||
				lamp.Height < 1 || lamp.Height > PlayfieldHeight-lamp.Y || len(lamp.Mask) != (lamp.Width/8)*lamp.Height {
				return fmt.Errorf("invalid lamp at (%d,%d)", lamp.X, lamp.Y)
			}
		}
	}
	for _, s := range records.RampSwitches {
		if !hasRamps || s.Left < 0 || s.Left > s.Right || s.Right >= PlayfieldWidth ||
			s.Top < 0 || s.Top > s.Bottom || s.Bottom >= PlayfieldHeight {
			return fmt.Errorf("invalid ramp switch at (%d,%d)", s.Left, s.Top)
		}
	}
	if records.Zones != nil {
		return validateAmigaZones(records, hasRamps)
	}
	return nil
}

func readAmigaPlayfield(path string) (*image.Paletted, error) {
	d, err := readAmigaFile(path, 1<<20)
	if err != nil {
		return nil, err
	}
	config, err := png.DecodeConfig(bytes.NewReader(d))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if config.Width != PlayfieldWidth || config.Height != PlayfieldHeight {
		return nil, fmt.Errorf("%s: expected a %d × %d playfield", path, PlayfieldWidth, PlayfieldHeight)
	}
	decoded, err := png.Decode(bytes.NewReader(d))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	img, ok := decoded.(*image.Paletted)
	if !ok || len(img.Palette) != 64 {
		return nil, fmt.Errorf("%s: expected an indexed image with 64 colors", path)
	}
	return img, nil
}

func readAmigaPlanes(dir, name string, rows, planes int) (*AmigaBitplanes, error) {
	pixels, err := readAmigaRegion(filepath.Join(dir, name), rows*planes*(PlayfieldWidth/8))
	if err != nil {
		return nil, err
	}
	return &AmigaBitplanes{data: pixels, rows: rows, planes: planes}, nil
}

func readAmigaRegion(path string, size int) ([]byte, error) {
	d, err := readAmigaFile(path, size)
	if err != nil {
		return nil, err
	}
	if len(d) != size {
		return nil, fmt.Errorf("%s: got %d bytes, need %d", path, len(d), size)
	}
	return d, nil
}

func readAmigaFile(path string, limit int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	d, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(d) > limit {
		return nil, fmt.Errorf("%s: exceeds %d bytes", path, limit)
	}
	return d, nil
}
