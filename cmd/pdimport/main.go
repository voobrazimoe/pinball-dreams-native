// Command pdimport creates an EXE-free data folder from a local DOS or Deluxe installation.
package main

import (
	"fmt"
	"os"

	"pinballdreams/internal/install"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: pdimport SOURCE NEW_DIRECTORY")
		os.Exit(2)
	}
	if err := install.ImportNew(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
