//go:build recomp

// Command pdrecomp runs the translated PD.EXE or PD2.EXE headless, like
// tools/oracle.py, and writes the same JSON dump so the two can be
// compared frame by frame. Build the translation first (see docs/recomp.md).
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"pinballdreams/build/gen/pd"
	"pinballdreams/build/gen/pd2"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/port"
	"pinballdreams/internal/x86"
)

type key struct {
	frame int
	code  uint8
	down  bool
}

func main() {
	exe := flag.String("exe", "game/DREAMS1/PD.EXE", "PD.PDA, PD2.PDA or the original table program")
	table := flag.Int("table", 0, "table number 0-3")
	frames := flag.Int("frames", 300, "frames to run")
	keys := flag.String("keys", "", "FRAME:SCANCODE:1|0,...")
	dump := flag.String("dump", "", "JSON lines output")
	shots := flag.String("shots", "", "frames to save as build/shot_FRAME.png")
	wav := flag.String("wav", "", "also play the sound driver and write it as a 48 kHz WAV")
	ported := flag.Bool("port", false, "run the hand-written routines (internal/port) instead of the translated ones")
	flag.Parse()
	prog := dos.Program{New: func(c *x86.CPU) { pd.New(c) }, Names: pd.Names, Vars: pd.Vars, DataSeg: pd.DataSegment, Segs: pd.Segs, Setup: pd.Setup}
	if strings.EqualFold(strings.TrimSuffix(filepath.Base(*exe), filepath.Ext(*exe)), "PD2") {
		prog = dos.Program{New: func(c *x86.CPU) { pd2.New(c) }, Names: pd2.Names, Vars: pd2.Vars, DataSeg: pd2.DataSegment, Segs: pd2.Segs, Setup: pd2.Setup}
	}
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
	m, err := dos.Load(*exe, prog, *table)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if t := os.Getenv("PD_ITRACE"); t != "" {
		f, err := os.Create(t)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		w := bufio.NewWriterSize(f, 1<<20)
		defer f.Close()
		defer w.Flush()
		c := m.C
		var rec [24]byte
		c.Trace = func(a uint16) {
			for i, v := range []uint16{a, c.AX, c.BX, c.CX, c.DX, c.SI, c.DI, c.BP, c.SP, c.DS, c.ES, c.Flags() & 0x8C1} {
				rec[2*i], rec[2*i+1] = byte(v), byte(v>>8)
			}
			w.Write(rec[:])
		}
	}
	var out *bufio.Writer
	if *dump != "" {
		f, err := os.Create(*dump)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		out = bufio.NewWriter(f)
		defer out.Flush()
	}
	names := make([]string, 0, len(prog.Vars))
	for n, off := range prog.Vars {
		if off < 0xFFFF {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	want := map[int]bool{}
	for _, f := range strings.Split(*shots, ",") {
		if n, err := strconv.Atoi(f); err == nil {
			want[n] = true
		}
	}
	if *ported || m.C.Orig[prog.Names["start"]] == nil || strings.EqualFold(filepath.Ext(*exe), ".PDA") {
		if _, err := port.Install(m.C, prog); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	var pcm []byte
	if *wav != "" {
		m.Sound = dos.NewSound()
		defer func() { writeWAV(*wav, pcm) }()
	}
	m.OnFrame = func(m *dos.Machine) bool {
		if m.Sound != nil {
			due := int(float64(m.Frame+1) * 48000 / 70.086)
			pcm = append(pcm, m.Sound.Render(due-len(pcm)/4)...)
		}
		if want[m.Frame] {
			img := image.NewRGBA(image.Rect(0, 0, 320, m.VGA.Scanlines()))
			m.VGA.Render(img)
			f, err := os.Create(fmt.Sprintf("build/shot_%d.png", m.Frame))
			if err == nil {
				png.Encode(f, img)
				f.Close()
			}
		}
		for len(ks) > 0 && ks[0].frame <= m.Frame {
			m.SetKey(ks[0].code, ks[0].down)
			ks = ks[1:]
		}
		if out != nil {
			st := map[string]int{"frame": m.Frame}
			for _, n := range names {
				st[n] = int(m.C.RW(m.DataSeg, prog.Vars[n]))
			}
			b, _ := json.Marshal(st)
			out.Write(append(b, '\n'))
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

func writeWAV(path string, pcm []byte) {
	h := make([]byte, 44)
	copy(h, "RIFF")
	le := func(o int, v uint32) { h[o], h[o+1], h[o+2], h[o+3] = byte(v), byte(v>>8), byte(v>>16), byte(v>>24) }
	le(4, uint32(36+len(pcm)))
	copy(h[8:], "WAVEfmt ")
	le(16, 16)
	h[20], h[22] = 1, 2
	le(24, 48000)
	le(28, 48000*4)
	h[32], h[34] = 4, 16
	copy(h[36:], "data")
	le(40, uint32(len(pcm)))
	os.WriteFile(path, append(h, pcm...), 0o644)
}
