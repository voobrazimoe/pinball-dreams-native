// Command pdshot traces a native serve and spring launch from imported
// Amiga collision data.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"strconv"

	"pinballdreams/internal/engine"
	"pinballdreams/internal/gamedata"
)

type referenceFrame struct {
	Frame int
	Ball  [4]int
	Mode  int
}

func main() {
	root := flag.String("amiga-media", "", "folder written by pdimport -amiga-media")
	number := flag.Int("table", 0, "table number 0-3")
	frames := flag.Int("frames", 360, "number of frames starting with the serve request")
	hold := flag.Int("hold", 50, "frames to hold the spring")
	release := flag.Int("release", 270, "frame on which to release the spring")
	oracle := flag.String("oracle", "", "matching local PUAE collision trace JSONL")
	flag.Parse()
	if err := run(*root, *number, *frames, *hold, *release, *oracle); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(root string, number, frames, hold, release int, oracle string) error {
	if root == "" || hold <= 0 || release < hold || release >= frames {
		return fmt.Errorf("provide -amiga-media and hold the spring within the requested frames")
	}
	table, err := gamedata.LoadAmigaTable(root, number)
	if err != nil {
		return err
	}
	shot, err := engine.NewAmigaShot(table)
	if err != nil {
		return err
	}
	var reference *json.Decoder
	if oracle != "" {
		input, err := os.Open(oracle)
		if err != nil {
			return err
		}
		defer input.Close()
		reference = json.NewDecoder(input)
		var before referenceFrame
		if err := reference.Decode(&before); err != nil || before.Frame != -1 {
			return fmt.Errorf("PUAE trace must start with the frame before the serve request")
		}
	}
	out := csv.NewWriter(os.Stdout)
	header := []string{"frame", "native_phase", "native_x", "native_y", "native_vx", "native_vy", "native_contact_kind", "native_event"}
	if reference != nil {
		header = append(header, "puae_mode", "puae_x", "puae_y", "puae_vx", "puae_vy", "dx_pixels", "dy_pixels")
	}
	if err := out.Write(header); err != nil {
		return err
	}
	for frame := range frames {
		sample, err := shot.Step(release-hold <= frame && frame < release)
		if err != nil {
			return err
		}
		row := []string{
			strconv.Itoa(frame), string(sample.Phase), decimal(sample.Position[0]), decimal(sample.Position[1]),
			decimal(sample.Velocity[0]), decimal(sample.Velocity[1]), "", "",
		}
		if sample.Contact != nil {
			row[6] = strconv.Itoa(int(sample.Contact.Kind))
		}
		for i, event := range sample.Events {
			if i != 0 {
				row[7] += " "
			}
			row[7] += strconv.Itoa(event)
		}
		if reference != nil {
			var ref referenceFrame
			if err := reference.Decode(&ref); err != nil {
				return fmt.Errorf("read PUAE frame %d: %w", frame, err)
			}
			if frame != ref.Frame {
				return fmt.Errorf("expected PUAE frame %d, got %d", frame, ref.Frame)
			}
			row = append(row, strconv.Itoa(ref.Mode))
			if ref.Ball[0] == 0 && ref.Ball[1] == 0 {
				row = append(row, "", "", "", "", "", "")
			} else {
				row = append(row, strconv.Itoa(ref.Ball[0]), strconv.Itoa(ref.Ball[1]),
					decimal(float64(ref.Ball[2])/256), decimal(float64(ref.Ball[3])/256),
					strconv.Itoa(int(math.Floor(sample.Position[0]))-ref.Ball[0]),
					strconv.Itoa(int(math.Floor(sample.Position[1]))-ref.Ball[1]))
			}
		}
		if err := out.Write(row); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

func decimal(value float64) string {
	return strconv.FormatFloat(value, 'f', 6, 64)
}
