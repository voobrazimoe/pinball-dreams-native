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
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pdimport SOURCE NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-music DISK1 DISK2 NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-audio DISK1 DISK2 NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-playfields DISK2 NEW_DIRECTORY")
	}
	flag.Parse()
	var err error
	switch {
	case *playfields && !*amiga && !*modules && flag.NArg() == 2:
		err = install.ImportAmigaPlayfields(flag.Arg(0), flag.Arg(1))
	case *modules && !*amiga && !*playfields && flag.NArg() == 3:
		err = install.ImportAmigaMusic(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case *amiga && !*modules && !*playfields && flag.NArg() == 3:
		err = install.ImportAmigaAudio(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case !*amiga && !*modules && !*playfields && flag.NArg() == 2:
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
