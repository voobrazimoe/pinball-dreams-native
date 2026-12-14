// Command pdview writes playfield and geometry previews from local imports.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"strconv"
	"strings"

	"pinballdreams/internal/gamedata"
)

func main() {
	root := flag.String("game", "game", "folder that holds DREAMS1 and DREAMS2")
	program := flag.Int("program", 0, "0 = PD.EXE, 1 = PD2.EXE")
	amiga := flag.String("amiga-media", "", "folder written by pdimport -amiga-media")
	overlay := flag.String("overlay", "", "Amiga overlay: floor, floor-with-flippers, ramps, occlusion, ramp-occlusion, switches, lamps, flippers, zones, ramp-zones")
	pose := flag.Int("pose", 0, "flipper pose 0–16 with flippers or floor-with-flippers")
	collisionEvents := flag.String("collision-events", "", "comma-separated Amiga event IDs, applied in order to a collision overlay")
	table := flag.Int("table", 0, "table number 0-3")
	out := flag.String("png", "build/playfield.png", "output PNG")
	flag.Parse()
	var img image.Image
	var err error
	if *amiga != "" {
		if *program != 0 {
			fail(fmt.Errorf("Amiga media contains Dreams I tables only"))
		}
		var events []int
		if *collisionEvents != "" {
			for _, value := range strings.Split(*collisionEvents, ",") {
				id, err := strconv.Atoi(strings.TrimSpace(value))
				if err != nil || id < 0 {
					fail(fmt.Errorf("invalid collision event ID %q", value))
				}
				events = append(events, id)
			}
		}
		img, err = amigaView(*amiga, *table, *overlay, *pose, events)
	} else {
		if *collisionEvents != "" {
			fail(fmt.Errorf("-collision-events requires -amiga-media"))
		}
		if *overlay != "" {
			fail(fmt.Errorf("-overlay requires -amiga-media"))
		}
		var t *gamedata.Table
		t, err = gamedata.Load(*root, *program, *table)
		if err == nil {
			img = t.PlayfieldImage()
		}
	}
	if err != nil {
		fail(err)
	}
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if *amiga != "" {
		flags = os.O_CREATE | os.O_WRONLY | os.O_EXCL
	}
	f, err := os.OpenFile(*out, flags, 0666)
	if err != nil {
		fail(err)
	}
	err = png.Encode(f, img)
	closeErr := f.Close()
	if err != nil {
		fail(err)
	}
	if closeErr != nil {
		fail(closeErr)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
