//go:build recomp && pdnative

package engine

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/voobrazimoe/pinball-fantasies-native/trilogy/modplayer"

	"pinballdreams/internal/assets"
	"pinballdreams/internal/install"
	"pinballdreams/internal/options"
)

func TestStandaloneDOS(t *testing.T) {
	for id := 1; id <= 2; id++ {
		t.Run(fmt.Sprintf("DOS%d", id), func(t *testing.T) {
			key := fmt.Sprintf("PD_DOS%d_DIR", id)
			source := os.Getenv(key)
			if source == "" {
				t.Skip(key + " not set")
			}
			t.Setenv("PD_MENU", "")
			data, state := filepath.Join(t.TempDir(), "Data"), t.TempDir()
			if err := install.ImportNew(source, data); err != nil {
				t.Fatal(err)
			}
			// Upgrade an import made before the full flipper and startup records were supported.
			folder := filepath.Join(data, fmt.Sprintf("DREAMS%d", id))
			startup := filepath.Join(folder, assets.DOSIntroFolder)
			if err := os.Rename(startup, filepath.Join(t.TempDir(), "old-intro")); err != nil {
				t.Fatal(err)
			}
			// Version one omitted the tail of the flipper height list. Removing
			// just that span reconstructs a known old record for this fixture.
			program := []string{"PD.PDA", "PD2.PDA"}[id-1]
			record := filepath.Join(folder, program)
			b, err := os.ReadFile(record)
			if err != nil {
				t.Fatal(err)
			}
			begin, size := 46341, 44
			if id == 2 {
				begin, size = 46247, 10
			}
			if err := os.WriteFile(record, append(b[:begin:begin], b[begin+size:]...), 0600); err != nil {
				t.Fatal(err)
			}
			if err := install.Validate(data); !errors.Is(err, assets.ErrLegacyStandalone) {
				t.Fatalf("old collision data was not flagged for upgrade: %v", err)
			}
			if err := install.EnsureImport(source, data); err != nil {
				t.Fatal(err)
			}
			if !install.Imported(data) || install.Standalone(data) != id {
				t.Fatal("unrecognized import")
			}
			if err := filepath.WalkDir(data, func(path string, d os.DirEntry, err error) error {
				switch strings.ToUpper(filepath.Ext(path)) {
				case ".EXE", ".COM", ".SDR":
					t.Errorf("unexpected import %s", path)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
			// Run from a copy with no link back to the original source folder.
			copyDir := filepath.Join(t.TempDir(), "Copy")
			if err := install.ImportNew(data, copyDir); err != nil {
				t.Fatal(err)
			}
			data = copyDir
			testDOSSession(t, data, state, id, nil)
		})
	}
}

func testDOSSession(t *testing.T, data, state string, id int, checkSong func(string, *modplayer.Module)) {
	t.Helper()
	p := tablePrograms()
	testDOSOpening(t, p, data, state, id, checkSong)
	c, err := LoadCore(p, data, state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	e := c.e
	clock := menuClock(e)
	clock.run(sec)
	if !e.InMenu() || e.m.Sound.Player == nil {
		t.Fatal("missing selector or song")
	}
	if checkSong != nil {
		checkSong("SELECT", e.m.Sound.Player.Module)
	}
	title := bytes.Clone(e.Frame().Pix)
	saveShot(t, e, fmt.Sprintf("selector%d", id))
	e.Key(0x39)
	clock.run(2 * sec)
	if bytes.Equal(title, e.Frame().Pix) {
		t.Fatal("missing score page")
	}
	saveShot(t, e, fmt.Sprintf("scores%d", id))
	for i := range 4 {
		e.Key(0x3b + byte(i))
		clock.run(3 * sec)
		_, mode, tb, q := e.State()
		if q || int(tb) != 4*(id-1)+i || mode != ModeAttract || e.m.Sound.Player == nil {
			t.Fatalf("F%d table %d mode %d quit %v player %v", i+1, tb, mode, q, e.m.Sound.Player != nil)
		}
		if checkSong != nil {
			checkSong(fmt.Sprintf("LEVEL%d", i+1), e.m.Sound.Player.Module)
		}
		checkFlipperContacts(t, e, int(tb))
		e.Key(0x3b)
		clock.run(2 * sec)
		e.SetAction(Spring, true)
		clock.run(sec)
		e.SetAction(Spring, false)
		// Catch the first launch even on a short ball.
		for j := 0; j < 100 && e.m.DataByte("game_state") != 5; j++ {
			clock.run(sec / 20)
		}
		if e.m.DataByte("game_state") != 5 || e.Frame().Rect.Dy() != 200 {
			t.Fatalf("table %d failed launch, state %d", tb, e.m.DataByte("game_state"))
		}
		// Esc during play returns to attract. Esc there asks to quit.
		e.Key(1)
		clock.run(sec)
		e.Key(1)
		clock.run(sec)
		e.Key(0x15)
		clock.run(3 * sec)
		if !e.InMenu() {
			t.Fatalf("no return from table %d", tb)
		}
		if b, err := os.ReadFile(filepath.Join(state, fmt.Sprintf("DOS%d", id), install.Seeds[id-1])); err != nil || len(b) != 144 {
			t.Fatalf("scores: %v, %d bytes", err, len(b))
		}
	}
	e.Key(1)
	clock.run(sec)
	if !e.ended {
		t.Fatal("Esc did not quit")
	}
	checkDOSOptions(t, p, data, state, c.state, id)
	t.Setenv("PD_MENU", "off")
	saveTable(c.state, 4*(2-id)+3)
	direct, err := LoadCore(p, data, state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer direct.Close()
	clock = menuClock(direct.e)
	clock.run(2 * sec)
	if direct.e.Table() != 4*(id-1)+3 || direct.Frame().Rect.Dy() != 350 {
		t.Fatal("wrong direct table or resolution")
	}
	direct.Key(0x0f)
	clock.run(2 * sec)
	if direct.e.Table() != 4*(id-1) || direct.e.ended {
		t.Fatal("Tab crossed editions")
	}
}

func testDOSOpening(t *testing.T, p Programs, data, state string, id int, checkSong func(string, *modplayer.Module)) {
	t.Helper()
	p.Intro = true
	c, err := LoadCore(p, data, state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	e := c.e
	if !e.intro || e.m.Sound.Player == nil {
		t.Fatal("missing startup slides or music")
	}
	if checkSong != nil {
		checkSong("INTRO", e.m.Sound.Player.Module)
	}
	path, _, err := e.exe(e.table)
	if err != nil {
		t.Fatal(err)
	}
	program := "PD.EXE"
	if id == 2 {
		program = "PD2.EXE"
	}
	opening, err := loadDOSIntro(path, program)
	if err != nil || opening == nil {
		t.Fatalf("startup data: %v", err)
	}
	audible := false
	clock := testClock{now: epoch, step: func(now int64) {
		e.Advance(now, func(pcm []byte) {
			if audible {
				return
			}
			for _, sample := range pcm {
				if sample != 0 {
					audible = true
					break
				}
			}
		})
	}}
	fade := 16 * id
	for i, slide := range assets.DOSIntroSlides(program) {
		if i > 0 {
			prev := opening.slides[i-1]
			for range 2*fade + prev.HoldFrames {
				clock.now = e.next() + 100
				clock.step(clock.now)
			}
		}
		for j, want := range opening.pictures[i] {
			if got := e.m.VGA.Planes[j&3][j>>2]; got != want {
				t.Fatalf("%s pixel %d differs", slide.File, j)
			}
		}
	}
	if !audible {
		t.Fatal("intro music is silent")
	}
	for tries := 0; tries < 200 && e.intro && e.Frame().Rect.Dx() != 640; tries++ {
		clock.run(sec / 20)
	}
	if !e.intro || e.Frame().Rect.Dx() != 640 || e.Frame().Rect.Dy() != 200 {
		t.Fatal("credits failed to scroll in 640x200")
	}
	e.Key(0x39)
	clock.run(sec)
	if !e.InMenu() {
		t.Fatal("Space did not skip credits to the selector")
	}
}

// Probe from above both blades while the table is paused at a frame
// boundary. The original turn uses 17 distinct collision poses.
func checkFlipperContacts(t *testing.T, e *Engine, table int) {
	t.Helper()
	m, c := e.m, e.m.C
	snapshot := *c
	defer func() { *c = snapshot }()
	ds, vars := m.DataSeg, m.Prog.Vars
	mirror := c.RW(ds, vars["mirror_width"])
	for _, side := range []struct {
		frameAddr, x uint16
		kind         uint8
	}{
		{vars["left_flipper_drawn"], 100, 1},
		{vars["right_flipper_drawn"], mirror - 100, 2},
	} {
		original := c.RB(ds, side.frameAddr)
		for pose := byte(0); pose <= 16; pose++ {
			c.WB(ds, side.frameAddr, pose)
			hit := false
			for y := uint16(418); y < 490; y++ {
				c.BX, c.DX, c.CX, c.AX = side.x, y, 0, 1
				c.WB(ds, vars["dir_y"], 1)
				c.Push(0)
				c.Call(m.Prog.Names["ball_probe"])
				if c.CF && c.ZF && c.RB(ds, vars["cell_kind"]) == side.kind {
					hit = true
					break
				}
			}
			if !hit {
				t.Errorf("table %d, flipper %d pose %d has no contact in the playfield", table, side.kind, pose)
			}
		}
		c.WB(ds, side.frameAddr, original)
	}
}

func checkDOSOptions(t *testing.T, p Programs, data, state, editionState string, id int) {
	t.Helper()
	core, err := LoadCore(p, data, state, epoch)
	if err != nil {
		t.Fatal(err)
	}
	defer core.Close()
	core.SetCRTSupport(true)
	clock := menuClock(core.e)
	tap := func(code uint8) {
		core.Key(code)
		clock.run(sec / 4)
	}
	clock.run(sec / 2)
	menu := bytes.Clone(core.Frame().Pix)
	tap(0x44) // F10
	if bytes.Equal(core.Frame().Pix, menu) {
		t.Fatal("F10 did not open settings")
	}
	saveShot(t, core.e, fmt.Sprintf("dos-options-%d", id))
	// The title starts with an S. It should contain ink and transparent
	// pixels in both editions, including the first glyph's padding.
	frame := core.Frame()
	ink := 0
	for y := 12; y < 22; y++ {
		for x := 16; x < 24; x++ {
			if frame.RGBAAt(x, y) != frame.RGBAAt(0, 0) {
				ink++
			}
		}
	}
	if ink == 0 || ink == 80 {
		t.Fatalf("settings glyph is blank or opaque (%d ink pixels)", ink)
	}

	// The Windows host delivers both Down and the held spring action.
	// Keep the spring held longer than the raw key pulse.
	down := func(want int) {
		core.Key(0x50)
		if err := core.SetAction(uint32(Spring), true); err != nil {
			t.Fatal(err)
		}
		clock.run(sec / 3)
		frame := core.Frame()
		bg := frame.RGBAAt(0, 0)
		for row := 0; row <= len(dosOptionRows); row++ {
			selected := frame.RGBAAt(0, dosOptionY(row)) != bg
			if selected != (row == want) {
				t.Fatalf("Down selected wrong row: row %d selected %v, want %d", row, selected, want)
			}
		}
		if err := core.SetAction(uint32(Spring), false); err != nil {
			t.Fatal(err)
		}
	}
	tap(0x1c) // Enter changes the resolution and stays in the panel.
	down(1)
	tap(0x39) // Space still changes the ball count.
	down(2)
	tap(0x1c)
	down(3)
	tap(0x1c) // Lottes
	if core.State().CRT != 1 || options.LoadCRT(editionState) != 0 {
		t.Fatal("CRT did not preview before saving")
	}
	down(4)
	tap(0x1c) // jingles only
	down(dosHeadphonesRow)
	tap(0x1c)
	if !core.headphones.On || options.NewHeadphonesControl(editionState).On {
		t.Fatal("HEADPHONES did not work before saving")
	}
	down(len(dosOptionRows))
	saveShot(t, core.e, fmt.Sprintf("dos-options-save-%d", id))
	down(0)
	tap(0x48) // Up wraps to Save and Exit.
	tap(0x1c)
	record, err := os.ReadFile(filepath.Join(editionState, options.Name))
	if err != nil {
		t.Fatal(err)
	}
	if len(record) != 13 || record[0] != 2 || record[2] != 2 || record[3] != 2 || record[12] != 2 {
		t.Fatalf("unexpected settings record %x", record)
	}
	if got := options.LoadMusic(editionState).String(); got != "jingles" {
		t.Fatalf("music mode %s", got)
	}
	if core.State().CRT != 1 || options.LoadCRT(editionState) != 1 {
		t.Fatal("CRT profile wasn't applied and saved")
	}
	if !core.headphones.On || !options.NewHeadphonesControl(editionState).On {
		t.Fatal("HEADPHONES is not saved")
	}
	tap(0x44)
	for range dosCRTRow {
		tap(0x0f)
	}
	tap(0x1c) // Hyllian
	if core.State().CRT != 2 || options.LoadCRT(editionState) != 1 {
		t.Fatal("second CRT change did not preview")
	}
	tap(1) // Save and exit from the CRT row.
	if after, err := os.ReadFile(filepath.Join(editionState, options.Name)); err != nil || !bytes.Equal(after, record) {
		t.Fatalf("CRT change altered the DOS options record: %v", err)
	}
	if core.State().CRT != 2 || options.LoadCRT(editionState) != 2 {
		t.Fatal("Escape did not save CRT")
	}
	tap(0x3b)
	clock.run(3 * sec)
	m := core.e.m
	if core.e.Table() != (id-1)*4 || core.e.InMenu() || core.Frame().Rect.Dy() != 350 {
		t.Fatalf("high resolution table did not open: %v", core.Frame().Rect)
	}
	if m.DataByte("options") != 5 || m.DataByte("difficulty") != 2 {
		t.Fatal("table did not load balls or angle")
	}
	tap(0x3b) // game for one player
	clock.run(2 * sec)
	if m.DataByte("gravity_y") != 11 {
		t.Fatalf("high angle gravity: %d", m.DataByte("gravity_y"))
	}
}
