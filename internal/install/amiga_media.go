package install

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/media"

	"pinballdreams/internal/gamedata"
)

// ImportAmigaMedia exports the resources from two local Dreams disks
// in one staged operation. The results are a media bundle for inspection.
func ImportAmigaMedia(first, second, dst string) error {
	a, b, err := readDreamsDisks(first, second)
	if err != nil {
		return err
	}
	modules, tables, err := media.ReadDreamsMedia(a, b)
	if err != nil {
		return err
	}
	return importToNew(dst, func(stage string) error {
		music := filepath.Join(stage, "music")
		if err := os.Mkdir(music, 0700); err != nil {
			return err
		}
		for name, module := range modules {
			if err := os.WriteFile(filepath.Join(music, name+".MOD"), module, 0600); err != nil {
				return err
			}
		}
		for i, table := range tables {
			name := gamedata.AmigaTableNames[i]
			if err := writeAmigaTable(filepath.Join(stage, name), table); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}

func writeAmigaTable(dir string, table media.DreamsTableMedia) error {
	if err := os.Mkdir(dir, 0700); err != nil {
		return err
	}
	if err := writeAmigaPNG(filepath.Join(dir, "playfield.png"), table.Playfield); err != nil {
		return err
	}
	regions := []struct {
		name string
		data []byte
	}{
		{"floor-collision.bin", table.Floor},
		{"ramp-collision.bin", table.Ramps},
		{"ball-occlusion.bin", table.BallOcclusion},
		{"ramp-ball-occlusion.bin", table.RampOcclusion},
		{"ball-sprite.bin", table.BallSprite},
		{"flipper-frames.bin", table.FlipperFrames},
	}
	for _, region := range regions {
		if len(region.data) == 0 {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, region.name), region.data, 0600); err != nil {
			return err
		}
	}
	records := gamedata.AmigaTableRecords{
		Serve:        &table.Serve,
		Flippers:     table.Flippers,
		LampGroups:   table.LampGroups,
		RampSwitches: table.RampSwitches,
		Zones:        &table.Zones,
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "table.json"), append(data, '\n'), 0600)
}

func writeAmigaPNG(path string, img image.Image) error {
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	err = png.Encode(out, img)
	closeErr := out.Close()
	if err != nil {
		return fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	return closeErr
}
