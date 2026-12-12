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
	history := flag.Bool("history", false, "open F9 and capture the flags, browser, table list and a table page")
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
	if *history {
		m.Mouse.Present = true
		*frames = max(*frames, historyEnd)
	}
	m.Exec = func(m *dos.Machine, path, tail string) error {
		fmt.Printf("frame %d: exec %s%s (cwd %s)\n", m.Frame, path, tail, m.Cwd())
		return nil
	}
	var shotErr error
	m.OnFrame = func(m *dos.Machine) bool {
		if *history {
			if page := historyFrame(m); page != "" {
				shotErr = saveFrame(m, "build/history_"+page+".png")
				if shotErr != nil {
					return false
				}
			}
		}
		if want[m.Frame] {
			shotErr = saveFrame(m, fmt.Sprintf("build/menu_%d.png", m.Frame))
			if shotErr != nil {
				return false
			}
		}
		for len(ks) > 0 && ks[0].frame <= m.Frame {
			m.SetKey(ks[0].code, ks[0].down)
			ks = ks[1:]
		}
		return m.Frame < *frames
	}
	why, err := m.Run()
	if shotErr != nil {
		err = shotErr
	}
	if *history && err == nil && (m.Frame < historyEnd || !m.VGA.SVGA) {
		err = fmt.Errorf("history did not reach a VESA table page at frame %d", m.Frame)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Printf("stopped after %d frames: %s\n", m.Frame, why)
}

const historyEnd = 1300

// Use the menu's own mouse driver and give each fade time to finish.
// The pointer starts on the British flag. The list opens under Name.
func historyFrame(m *dos.Machine) string {
	switch m.Frame {
	case 400:
		m.SetKey(0x43, true)
	case 408:
		m.SetKey(0x43, false)
	case 600:
		m.Mouse.Buttons |= 1
		return "flags"
	case 608, 948, 1108:
		m.Mouse.Buttons &^= 1
	case 900:
		m.Mouse.Move(150-m.Mouse.X, 65-m.Mouse.Y)
		return "browser"
	case 940:
		m.Mouse.Buttons |= 1
	case 1060:
		m.Mouse.Move(0, 65-m.Mouse.Y)
		return "list"
	case 1100:
		m.Mouse.Buttons |= 1
	case historyEnd:
		return "page"
	}
	return ""
}

func saveFrame(m *dos.Machine, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, m.VGA.Width(), m.VGA.Scanlines()))
	m.VGA.Render(img)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("frame %d: %s (%dx%d)\n", m.Frame, path, img.Rect.Dx(), img.Rect.Dy())
	return nil
}
