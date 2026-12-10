//go:build recomp

// Command pdmenu runs the translated Deluxe menu (DDPCMAIN.EXE) headless:
// it presses keys at given frames and saves screenshots, so the menu can be
// checked without a window. Build the translation first (see docs/recomp.md).
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"sort"
	"strconv"
	"strings"

	"pinballdreams/build/gen/menu"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

type key struct {
	frame int
	code  uint8
	down  bool
}

func main() {
	exe := flag.String("exe", "game/DELUXE/DDPCMAIN.EXE", "DDPCMAIN.EXE")
	frames := flag.Int("frames", 300, "frames to run")
	keys := flag.String("keys", "", "FRAME:SCANCODE:1|0,...")
	shots := flag.String("shots", "", "frames to save as build/menu_FRAME.png")
	flag.Parse()
	prog := dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment}
	var ks []key
	for _, k := range strings.Split(*keys, ",") {
		if k == "" {
			continue
		}
		p := strings.Split(k, ":")
		f, _ := strconv.Atoi(p[0])
		c, _ := strconv.ParseUint(p[1], 0, 8)
		ks = append(ks, key{f, uint8(c), p[2] == "1"})
	}
	sort.SliceStable(ks, func(i, j int) bool { return ks[i].frame < ks[j].frame })
	want := map[int]bool{}
	for _, f := range strings.Split(*shots, ",") {
		if n, err := strconv.Atoi(f); err == nil {
			want[n] = true
		}
	}
	m, err := dos.LoadArgs(*exe, prog, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	m.Exec = func(m *dos.Machine, path, tail string) error {
		fmt.Printf("frame %d: exec %s%s (cwd %s)\n", m.Frame, path, tail, m.Cwd())
		return nil
	}
	m.OnFrame = func(m *dos.Machine) bool {
		if want[m.Frame] {
			img := image.NewRGBA(image.Rect(0, 0, 320, m.VGA.Scanlines()))
			m.VGA.Render(img)
			if f, err := os.Create(fmt.Sprintf("build/menu_%d.png", m.Frame)); err == nil {
				png.Encode(f, img)
				f.Close()
			}
		}
		for len(ks) > 0 && ks[0].frame <= m.Frame {
			m.SetKey(ks[0].code, ks[0].down)
			ks = ks[1:]
		}
		return m.Frame < *frames
	}
	why, err := m.Run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("stopped after %d frames: %s\n", m.Frame, why)
}
