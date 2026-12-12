//go:build menuoracle && !pdnative

package deluxe_test

import (
	"crypto/sha256"
	"fmt"
	"image"
	"maps"
	"path/filepath"
	"strings"
	"testing"

	"pinballdreams/build/gen/menu"
	"pinballdreams/internal/deluxe"
	"pinballdreams/internal/dos"
	"pinballdreams/internal/x86"
)

// Compare the visible pixels, including the menu's own cursors. The
// reference and all input data are generated locally from the same disc.
func TestMenuOracle(t *testing.T) {
	original := dos.Program{New: func(c *x86.CPU) { menu.New(c) }, Names: menu.Names, Vars: menu.Vars, DataSeg: menu.DataSegment}
	for _, tc := range []struct {
		name   string
		key    byte
		clicks map[int]image.Point
		shots  []int
	}{
		{"idle", 0, nil, []int{50, 99, 356, 400, 2250, 2350, 2610, 2900, 3200, 3500, 3900}},
		{"edge", 0, map[int]image.Point{350: {300, 170}}, []int{99, 340, 349, 550, 610}},
		{"mouse", 0, map[int]image.Point{180: {350, 70}}, []int{99, 150, 360, 450}},
		{"table", 0x40, nil, []int{99, 200, 400}},
		{"options", 0x44, map[int]image.Point{250: {580, 160}, 450: {580, 132}}, []int{200, 400, 550}},
		{"factory", 0x43, map[int]image.Point{250: {110, 155}, 450: {300, 65}, 650: {250, 205}}, []int{200, 400, 550, 750}},
		{"designer", 0x43, map[int]image.Point{250: {110, 40}, 450: {480, 65}, 650: {250, 170}}, []int{200, 400, 550, 750}},
		{"year", 0x43, map[int]image.Point{250: {480, 50}, 450: {250, 120}, 650: {250, 185}}, []int{200, 400, 550, 750}},
		{"spanish", 0x43, map[int]image.Point{250: {480, 160}, 450: {150, 65}, 650: {150, 33}}, []int{200, 400, 550, 750}},
		{"cancel", 0x44, map[int]image.Point{250: {580, 160}, 350: {380, 183}}, []int{200, 325, 500}},
		{"history", 0x43, map[int]image.Point{250: {320, 100}, 450: {150, 65}, 650: {150, 65}, 850: {609, 450}, 950: {525, 450}, 1050: {496, 450}}, []int{200, 400, 550, 750, 900, 1000, 1200}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := func(prog dos.Program) map[int]string {
				m := load(t, prog)
				shots := map[int]string{}
				m.OnFrame = func(m *dos.Machine) bool {
					f := m.Frame
					if tc.key != 0 && (f == 100 || f == 104) {
						m.SetKey(tc.key, f == 100)
					}
					if pt, ok := tc.clicks[f+12]; ok {
						m.Mouse.Move(pt.X-m.Mouse.X, pt.Y-m.Mouse.Y)
					}
					if _, ok := tc.clicks[f]; ok {
						m.Mouse.Buttons = 1
					}
					if _, ok := tc.clicks[f-4]; ok {
						m.Mouse.Buttons = 0
					}
					for _, frame := range tc.shots {
						if f == frame {
							v := m.VGA
							img := image.NewRGBA(image.Rect(0, 0, v.Width(), v.Scanlines()))
							v.Render(img)
							shots[f] = fmt.Sprintf("%x/%x", sha256.Sum256(img.Pix), sha256.Sum256(m.Sound.Render(512)))
						}
					}
					return f < tc.shots[len(tc.shots)-1]
				}
				var events []string
				m.Exec = func(m *dos.Machine, path, tail string) error {
					if strings.HasSuffix(strings.ToUpper(path), ".EXE") {
						events = append(events, fmt.Sprintf("%d %s %s", m.Frame, strings.ToUpper(filepath.Base(path)), tail))
					}
					return nil
				}
				if why, err := m.Run(); err != nil || why != "frames" {
					t.Fatalf("menu stopped at %d: %s %v", m.Frame, why, err)
				}
				shots[-1] = fmt.Sprint(events)
				return shots
			}
			want, got := run(original), run(deluxe.Program())
			if !maps.Equal(got, want) {
				for i, a := range want {
					if got[i] != a {
						t.Errorf("frame %d: got %s, want %s", i, got[i], a)
					}
				}
			}
		})
	}
}
