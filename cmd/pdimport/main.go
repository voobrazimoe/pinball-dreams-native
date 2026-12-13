// Command pdimport imports local DOS and Deluxe game data or sample
// banks from the original Amiga disks.
package main

import (
	"flag"
	"fmt"
	"os"

	"pinballdreams/internal/install"
)

func main() {
	amiga := flag.Bool("amiga-audio", false, "extract the six Dreams sample banks from two Amiga disks")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pdimport SOURCE NEW_DIRECTORY")
		fmt.Fprintln(os.Stderr, "       pdimport -amiga-audio DISK1 DISK2 NEW_DIRECTORY")
	}
	flag.Parse()
	var err error
	switch {
	case *amiga && flag.NArg() == 3:
		err = install.ImportAmigaAudio(flag.Arg(0), flag.Arg(1), flag.Arg(2))
	case !*amiga && flag.NArg() == 2:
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
