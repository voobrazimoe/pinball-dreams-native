// Command pdview writes a table's playfield as a PNG, from the player's
// own copy of the game. It checks that the data loaders work.
package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"

	"pinballdreams/internal/gamedata"
)

func main() {
	root := flag.String("game", "game", "folder that holds DREAMS1 and DREAMS2")
	program := flag.Int("program", 0, "0 = PD.EXE, 1 = PD2.EXE")
	table := flag.Int("table", 0, "table number 0-3")
	out := flag.String("png", "build/playfield.png", "output PNG")
	flag.Parse()
	t, err := gamedata.Load(*root, *program, *table)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	if err := png.Encode(f, t.PlayfieldImage()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
