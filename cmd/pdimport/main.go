// Command pdimport imports local DOS, Deluxe and Amiga game media.
package main

import (
	"flag"
	"fmt"
	"os"

	"pinballdreams/internal/install"
)

func main() {
	amiga := flag.Bool("amiga-audio", false, "extract the six Dreams sample banks from two Amiga disks")
	modules := flag.Bool("amiga-music", false, "export the complete Dreams soundtrack from two Amiga disks")
	playfields := flag.Bool("amiga-playfields", false, "export four static table images from Amiga Disk 2")
	media := flag.Bool("amiga-media", false, "export Dreams music, table images, sprites and collision data")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pdimport SOURCE NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-music DISK1 DISK2 NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-audio DISK1 DISK2 NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-playfields DISK2 NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-media DISK1 DISK2 NEW_DIRECTORY")
	}
	flag.Parse()
	modes := 0
	for _, enabled := range []bool{*amiga, *modules, *playfields, *media} {
		if enabled {
			modes++
		}
	}
	if modes > 1 {
		flag.Usage()
		os.Exit(2)
	}
	var err error
	switch {
	case *media && flag.NArg() == 3:
		err = install.ImportAmigaMedia(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case *playfields && flag.NArg() == 2:
		err = install.ImportAmigaPlayfields(flag.Arg(0), flag.Arg(1))
	case *modules && flag.NArg() == 3:
		err = install.ImportAmigaMusic(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case *amiga && flag.NArg() == 3:
		err = install.ImportAmigaAudio(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case modes == 0 && flag.NArg() == 2:
		err = install.ImportNew(flag.Arg(0), flag.Arg(1))
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
